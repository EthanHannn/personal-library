import hashlib
from contextlib import closing
import io
import json
from pathlib import Path
import sqlite3
import tarfile
import tempfile
import unittest
from unittest.mock import call, patch

import package_release
import release
import update_image


class ReleaseTests(unittest.TestCase):
    def test_nginx_gate_only_changes_library_https(self):
        original = "# config\n" + "\n".join(
            f"server {{\n    listen {port};\n    server_name {host}.private.xuexikuaile.fun;\n    location / {{ return 200; }}\n}}"
            for host in ("auth", "portal", "library") for port in ("80", "443 ssl http2"))
        result = release.maintenance_config(original)
        added = f"    if (-f {release.MARKER.as_posix()}) {{ return 503; }}\n"
        self.assertEqual(result.replace(added, ""), original)
        self.assertEqual(result.count(added), 1)
        self.assertGreater(result.index(added), result.rfind("listen 443"))
        with self.assertRaises(ValueError):
            release.maintenance_config(result)
        with self.assertRaises(ValueError):
            release.maintenance_config(original.replace("library.private", "unknown.private"))

    def test_bundle_detects_tampering_and_extra_files(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            asset = root / "image.tar"
            asset.write_bytes(b"verified-image")
            manifest = {"format": "personal-library/release@1", "revision": "a" * 40,
                        "schemaVersion": 8,
                        "imageId": "sha256:" + "b" * 64, "configId": "sha256:" + "c" * 64,
                        "imageRef": "personal-library:release-" + "a" * 12,
                        "files": {"image.tar": hashlib.sha256(asset.read_bytes()).hexdigest()}}
            (root / "package.json").write_text(json.dumps(manifest), encoding="utf-8")
            self.assertEqual(release.verify_bundle(root), manifest)
            asset.write_bytes(b"changed-image")
            with self.assertRaises(ValueError):
                release.verify_bundle(root)
            asset.write_bytes(b"verified-image")
            (root / "unexpected.py").write_bytes(b"extra")
            with self.assertRaises(ValueError):
                release.verify_bundle(root)

    def test_import_report_matches_packaged_schema_version(self):
        expected = package_release.schema_version(Path(__file__).resolve().parents[1])
        self.assertEqual(expected, 8)
        report = {"complete": True, "integrityCheck": "ok", "schemaVersion": expected,
                  "tables": [{"sourceRows": 1, "targetRows": 1,
                              "sourceSha256": "a" * 64, "targetSha256": "a" * 64}]}
        release.verify_import_report(report, expected)
        with self.assertRaisesRegex(ValueError, "integrity checks"):
            release.verify_import_report({**report, "schemaVersion": expected - 1}, expected)

    def test_first_switch_package_records_schema_v8(self):
        root = Path(__file__).resolve().parents[1]
        revision = "a" * 40
        image_ref = "personal-library:release-" + revision[:12]

        def fake_command(*args):
            if args[1] == "status":
                return ""
            if args[1] == "rev-parse" or "revision" in args[4]:
                return revision
            return "sha256:" + "b" * 64

        def fake_docker(args, *, check):
            self.assertTrue(check)
            if args[1] == "save":
                manifest = [{"RepoTags": [image_ref], "Config": "config.json"}]
                with tarfile.open(args[3], "w") as image:
                    for name, value in (("manifest.json", manifest), ("config.json", {})):
                        data = json.dumps(value).encode()
                        entry = tarfile.TarInfo(name)
                        entry.size = len(data)
                        image.addfile(entry, io.BytesIO(data))

        with tempfile.TemporaryDirectory() as temp:
            folder = Path(temp)
            evidence = folder / "evidence.json"
            evidence.write_text('{"complete":true,"issues":[],"files":[]}', encoding="utf-8")
            output = folder / "out"
            with (
                patch.object(package_release, "command", side_effect=fake_command),
                patch.object(package_release.subprocess, "run", side_effect=fake_docker),
            ):
                package_release.package(root, output, evidence, "personal-library:test")
            self.assertTrue((output / "release.tar.gz").is_file())
            packaged = release.verify_bundle(output / "package")
            self.assertEqual(packaged["schemaVersion"], 8)
            release.verify_import_report({"complete": True, "integrityCheck": "ok",
                                          "schemaVersion": 8,
                                          "tables": [{"sourceRows": 1, "targetRows": 1,
                                                      "sourceSha256": "c" * 64, "targetSha256": "c" * 64}]},
                                         packaged["schemaVersion"])

    def test_manifest_uses_target_timestamp_and_rejects_changed_body(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            novels = root / "novels"
            novels.mkdir()
            body = novels / "test.TXT"
            body.write_text("第一章\n真实测试。", encoding="utf-8")
            db = root / "legacy.db"
            with closing(sqlite3.connect(db)) as conn:
                conn.execute("CREATE TABLE books(filePath TEXT, hasContent INTEGER)")
                conn.execute("INSERT INTO books VALUES('test.TXT',1)")
                conn.commit()
            evidence = {"complete": True, "files": [{"path": "test.TXT", "encoding": "utf-8", **release.fingerprint(body)}]}
            evidence["files"][0]["modifiedNs"] = "1"
            out = root / "manifest.json"
            release.prepare_manifest(evidence, db, novels, out)
            result = json.loads(out.read_text(encoding="utf-8"))["files"][0]
            self.assertEqual(result["modifiedNs"], str(body.stat().st_mtime_ns))
            self.assertNotIn("sha256", result)
            body.write_text("第二章\n更新内容。", encoding="utf-8")
            with self.assertRaises(ValueError):
                release.prepare_manifest(evidence, db, novels, root / "changed.json")
            self.assertFalse((root / "changed.json").exists())

    def test_no_legacy_rollback_after_public_writes(self):
        with patch.object(release, "run") as run:
            with self.assertRaises(RuntimeError):
                release.rollback({"publicWritesOpened": True, "oldStopped": True, "createdContainers": [release.NEW]}, "original")
            run.assert_not_called()

    def test_failed_container_creation_still_recovers_old_service(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            nginx, marker = root / "nginx", root / "marker"
            nginx.write_text("maintenance", encoding="utf-8")
            marker.write_text("pending", encoding="utf-8")
            state = {"oldStopped": True, "createdContainers": [release.NEW]}
            with patch.object(release, "NGINX", nginx), patch.object(release, "MARKER", marker), patch.object(release, "run") as run, patch.object(release, "output", return_value=""), patch.object(release, "wait_healthy") as healthy:
                release.rollback(state, "original")
                run.assert_any_call("docker", "start", release.OLD)
                healthy.assert_called_once_with(6870)
            self.assertEqual(nginx.read_text(encoding="utf-8"), "original")
            self.assertFalse(marker.exists())
            self.assertTrue(state["rolledBack"])

    def test_update_image_restores_db_backup_when_health_fails_after_migrate(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            data = root / "data"
            data.mkdir()
            db_path = data / "library.db"
            with closing(sqlite3.connect(db_path)) as conn:
                conn.execute("PRAGMA journal_mode=WAL")
                conn.execute("CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY)")
                conn.execute("INSERT INTO schema_migrations VALUES (5)")
                conn.execute("CREATE TABLE comments(id TEXT PRIMARY KEY)")
                conn.commit()
            archive = root / "image.tar"
            archive.write_bytes(b"fake-image-tar")
            digest = hashlib.sha256(archive.read_bytes()).hexdigest()
            new_rev = "b" * 40
            container_state = {"rev": update_image.OLD_REVISION}

            def fake_run(*args, capture=False):
                if args[:2] == ("docker", "ps"):
                    return "new-cid"
                if "migrate" in args:
                    with closing(sqlite3.connect(db_path)) as conn:
                        conn.execute("DROP TABLE comments")
                        conn.execute("INSERT INTO schema_migrations VALUES (6)")
                        conn.commit()
                    return ""
                if args[:2] == ("docker", "run") and "-d" in args:
                    container_state["rev"] = new_rev
                    return ""
                if args[:2] == ("docker", "rename") and args[3] == update_image.NAME:
                    container_state["rev"] = update_image.OLD_REVISION
                    return ""
                return ""

            def fake_inspect(target):
                if target == update_image.NAME:
                    return {
                        "State": {"Running": True, "Health": {"Status": "healthy"}},
                        "Config": {
                            "Labels": {"org.opencontainers.image.revision": container_state["rev"]},
                            "Env": [f"{k}={v}" for k, v in update_image.ENV.items()],
                        },
                        "HostConfig": {"PortBindings": {"8080/tcp": [{"HostIp": "127.0.0.1", "HostPort": "6870"}]}},
                        "Mounts": [
                            {"Destination": "/data/library", "Source": str(data), "RW": True},
                            {"Destination": "/data/novels", "Source": "/opt/zhixuan-library/novels", "RW": False},
                        ],
                    }
                return {"Config": {"Labels": {"org.opencontainers.image.revision": new_rev}}}

            health_calls = 0

            def fake_healthy():
                nonlocal health_calls
                health_calls += 1
                if health_calls == 1:
                    raise RuntimeError("unhealthy")

            with patch.object(update_image, "ROOT", root), \
                 patch.object(update_image, "run", side_effect=fake_run), \
                 patch.object(update_image, "inspect", side_effect=fake_inspect), \
                 patch.object(update_image, "healthy", side_effect=fake_healthy), \
                 patch.object(update_image.os, "chown", create=True) as chown, \
                 patch.object(update_image, "cleanup_old_releases") as cleanup:
                with self.assertRaises(RuntimeError):
                    update_image.update(archive, digest, new_rev)
                cleanup.assert_not_called()
                chown.assert_any_call(db_path, 65532, 65532)

            self.assertFalse(archive.exists())
            self.assertEqual(update_image.schema_version(db_path), 5)
            with closing(sqlite3.connect(db_path)) as conn:
                journal = conn.execute("PRAGMA journal_mode").fetchone()[0]
                comments_tbl = conn.execute("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='comments'").fetchone()[0]
            self.assertEqual(journal, "wal")
            self.assertEqual(comments_tbl, 1)
            reports = list((root / "reports").glob("image-update-*.json"))
            self.assertEqual(len(reports), 1)
            report = json.loads(reports[0].read_text(encoding="utf-8"))
            self.assertEqual(report["state"], "failed")
            self.assertEqual(report["rollback"], "prior container and database healthy")
            self.assertEqual(report["schemaBefore"], 5)
            self.assertEqual(report["schemaAfter"], 6)

    def test_image_update_supports_optional_read_only_secrets(self):
        for has_secrets in (False, True):
            with self.subTest(has_secrets=has_secrets), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                secrets = root / "secrets"
                if has_secrets:
                    secrets.mkdir()
                revision = "b" * 40
                archive = root / "image.tar"
                archive.write_bytes(b"test image")
                container = {
                    "Image": "sha256:" + "1" * 64,
                    "State": {"Running": True, "Health": {"Status": "healthy"}},
                    "Config": {
                        "Labels": {"org.opencontainers.image.revision": update_image.OLD_REVISION},
                        "Env": [f"{key}={value}" for key, value in update_image.ENV.items()],
                    },
                    "HostConfig": {"PortBindings": {"8080/tcp": [{"HostIp": "127.0.0.1", "HostPort": "6870"}]}},
                    "Mounts": [
                        {"Destination": "/data/library", "Source": str(root / "data"), "RW": True},
                        {"Destination": "/data/novels", "Source": "/opt/zhixuan-library/novels", "RW": False},
                    ],
                }
                secret_mount = {"Destination": "/run/secrets/library", "Source": str(secrets), "RW": False}
                if has_secrets:
                    container["Mounts"].append(secret_mount)
                new = {"Config": {"Labels": {"org.opencontainers.image.revision": revision}}}
                with (
                    patch.object(update_image, "ROOT", root),
                    patch.object(update_image, "inspect", side_effect=[container, new, new]),
                    patch.object(update_image, "backup_db"),
                    patch.object(update_image, "schema_version", side_effect=[7, 8]),
                    patch.object(update_image, "healthy"),
                    patch.object(update_image, "cleanup_old_releases"),
                    patch.object(update_image, "run") as run,
                ):
                    update_image.update(archive, hashlib.sha256(archive.read_bytes()).hexdigest(), revision)
                launched = [call.args for call in run.call_args_list if call.args[:3] == ("docker", "run", "-d")]
                self.assertEqual(len(launched), 1)
                self.assertEqual(f"type=bind,src={secrets},dst=/run/secrets/library,readonly" in launched[0],
                                 has_secrets)
                report = json.loads(next((root / "reports").glob("*.json")).read_text(encoding="utf-8"))
                self.assertEqual((report["state"], report["schemaBefore"], report["schemaAfter"]),
                                 ("healthy", 7, 8))
                if has_secrets:
                    secret_mount["RW"] = True
                    with (
                        patch.object(update_image, "ROOT", root),
                        patch.object(update_image, "inspect", return_value=container),
                    ):
                        with self.assertRaisesRegex(ValueError, "mounts differ"):
                            update_image.verify_current()


class ImageUpdateRotationTests(unittest.TestCase):
    def setUp(self):
        folder = self.enterContext(tempfile.TemporaryDirectory())
        self.root = Path(folder)
        self.enterContext(patch.object(update_image, "ROOT", self.root))
        self.revision = "b" * 40
        self.container_id = "2" * 64
        self.previous_image = "sha256:" + "1" * 64
        self.current_image = "sha256:" + "2" * 64
        self.backups = self.root / "backups"
        self.report = {
            "state": "healthy",
            "revision": self.revision,
            "previousContainer": "personal-library-previous-20261208T010000Z",
            "backup": str(self.backups / "image-update-20261208T010000Z" / "library.db"),
        }

    def test_backup_rotation_preserves_latest_current_permanent_and_non_candidates(self):
        retained = {
            "20261014T095437Z-aa33b953d60a", "20261014T095437Z-other",
            "image-update-20261210T010000Z", "image-update-20261209T010000Z",
            "image-update-20261208T010000Z", "image-update-20261204T045004Z",
            "image-update-20261204T043748Z", "image-update-20261130T010000Z-extra",
            "image-update-20261129T010000Z", "image-update-20261128T010000Z",
        }
        expired = "image-update-20261127T010000Z"
        for name in retained | {expired}:
            (self.backups / name).mkdir(parents=True)
        (self.backups / expired / "library.db").touch()
        ordinary_file = self.backups / "image-update-20261212T010000Z"
        ordinary_file.touch()
        retained.add(ordinary_file.name)
        mounts = {self.backups.resolve() / "image-update-20261129T010000Z",
                  self.backups.resolve() / "image-update-20261128T010000Z" / "nested"}
        with patch.object(update_image, "mount_paths", return_value=mounts):
            update_image.cleanup_backups(self.report)
        self.assertEqual({path.name for path in self.backups.iterdir()}, retained)

    def test_symlink_candidate_is_never_followed(self):
        self.backups.mkdir()
        target = self.root / "target"
        target.mkdir()
        marker = target / "marker"
        marker.touch()
        link = self.backups / "image-update-20261201T000000Z"
        try:
            link.symlink_to(target, target_is_directory=True)
        except OSError as error:
            if getattr(error, "winerror", None) != 1314:
                raise
            self.skipTest("当前 Windows 用户无创建符号链接权限")
        for name in ("image-update-20261208T010000Z", "image-update-20261209T010000Z"):
            (self.backups / name).mkdir()
        with patch.object(update_image, "mount_paths", return_value=set()):
            update_image.cleanup_backups(self.report)
        self.assertTrue(link.is_symlink())
        self.assertTrue(marker.exists())

    def test_container_rotation_uses_exact_exited_candidates_and_keeps_rollback(self):
        expired = "personal-library-previous-20261203T010000Z"
        inventory = "\n".join((
            f"{expired} expired exited",
            f"{self.report['previousContainer']} rollback exited",
            f"{update_image.PINNED_PREVIOUS} pinned exited",
            "personal-library-previous-20261205T010000Z "
            "dd7bcc8b489843c25b248148be43ffca2c6ef0109ad9c290f2f9d6c0910103d1 exited",
            "personal-library-previous-20261201T010000Z-extra similar exited",
            "personal-library-previous-20261202T010000Z running running",
            "personal-library-previous-20261209T010000Z newest exited",
        ))
        with patch.object(update_image, "run", side_effect=[inventory, f"/{expired} exited", None]) as run:
            update_image.cleanup_containers(self.report)
        self.assertEqual(run.call_args_list[-2:], [
            call("docker", "container", "inspect", "--format", "{{.Name}} {{.State.Status}}",
                 "expired", capture=True),
            call("docker", "container", "rm", "expired"),
        ])
        self.assertEqual(run.call_count, 3)

    def test_image_rotation_protects_all_referenced_and_permanently_pinned_ids(self):
        stopped_image = "sha256:" + "3" * 64
        old_image = "sha256:" + "4" * 64
        pinned_image = "sha256:" + "5" * 64
        other_image = "sha256:" + "6" * 64
        old_tag = "personal-library:release-444444444444"
        inventory = "\n".join((
            f"personal-library:release-111111111111 {self.previous_image}",
            f"personal-library:release-222222222222 {self.current_image}",
            f"personal-library:release-333333333333 {stopped_image}",
            f"personal-library:release-fbaa785614c1 {pinned_image}",
            f"personal-library:release-555555555555 {pinned_image}",
            f"personal-library:release-666666666666-extra {other_image}",
            f"personal-portal:release-666666666666 {other_image}",
            f"{old_tag} {old_image}",
        ))
        references = f"{self.current_image}\n{stopped_image}"
        with patch.object(update_image, "run", side_effect=["running\nstopped", references,
                                                           inventory, old_image, None]) as run:
            update_image.cleanup_images(self.report, {self.current_image, self.previous_image})
        run.assert_any_call("docker", "container", "inspect", "--format", "{{.Image}}",
                            "running", "stopped", capture=True)
        self.assertEqual(run.call_args_list[-2:], [
            call("docker", "image", "inspect", "--format", "{{.Id}}", old_tag, capture=True),
            call("docker", "image", "rm", old_tag),
        ])
        self.assertEqual(run.call_count, 5)

    def test_incomplete_image_reference_inventory_stops_image_cleanup(self):
        with patch.object(update_image, "run", side_effect=["running\nstopped", self.current_image]) as run:
            with self.assertRaisesRegex(ValueError, "all container image references"):
                update_image.cleanup_images(self.report, {self.current_image, self.previous_image})
        self.assertEqual(run.call_count, 2)

    def test_post_release_recheck_blocks_cleanup_when_container_changes(self):
        variants = (
            f"different-container {self.current_image} true healthy {self.revision}",
            f"{self.container_id} {self.current_image} false healthy {self.revision}",
            f"{self.container_id} {self.current_image} true unhealthy {self.revision}",
            f"{self.container_id} {self.current_image} true healthy different-revision",
        )
        for variant in variants:
            with (
                self.subTest(variant=variant),
                patch.object(update_image, "run", return_value=variant),
                patch.object(update_image, "cleanup_backups") as backups,
                patch.object(update_image, "cleanup_containers") as containers,
                patch.object(update_image, "cleanup_images") as images,
            ):
                with self.assertRaisesRegex(ValueError, "no longer matches"):
                    update_image.cleanup_old_releases(self.report, self.container_id, self.previous_image)
                backups.assert_not_called()
                containers.assert_not_called()
                images.assert_not_called()

    def arrange_update(self):
        archive = self.root / "image.tar"
        archive.write_bytes(b"checked image")
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        self.enterContext(patch.object(update_image, "verify_current", return_value={"Image": self.previous_image}))
        config = {"Config": {"Labels": {"org.opencontainers.image.revision": self.revision}}}
        self.enterContext(patch.object(update_image, "inspect", return_value=config))
        self.enterContext(patch.object(update_image, "backup_db"))
        self.enterContext(patch.object(update_image, "schema_version", return_value=8))
        self.enterContext(patch.object(update_image, "healthy"))
        restore = self.enterContext(patch.object(update_image, "restore_db"))

        def fake_docker(*args, capture=False):
            if args[:3] == ("docker", "container", "inspect"):
                self.assertTrue(capture)
                return f"{self.container_id} {self.current_image} true healthy {self.revision}"
            return self.container_id

        run = self.enterContext(patch.object(update_image, "run", side_effect=fake_docker))
        return archive, digest, restore, run

    def test_cleanup_error_preserves_healthy_report_without_rollback(self):
        archive, digest, restore, run = self.arrange_update()
        expired = self.backups / "image-update-20261101T010000Z"
        another = self.backups / "image-update-20261031T010000Z"
        for path in (expired, another, self.backups / "image-update-20261202T010000Z",
                     self.backups / "image-update-20261201T010000Z"):
            path.mkdir(parents=True)

        def remove(path):
            persisted = json.loads(next((self.root / "reports").glob("*.json")).read_text(encoding="utf-8"))
            self.assertEqual(persisted["state"], "healthy")
            if path == expired:
                raise PermissionError("backup directory is busy")
            path.rmdir()

        with (
            patch.object(update_image, "mount_paths", return_value=set()),
            patch.object(update_image.shutil, "rmtree", side_effect=remove),
            patch.object(update_image, "cleanup_containers") as containers,
            patch.object(update_image, "cleanup_images") as images,
        ):
            update_image.update(archive, digest, self.revision)
        report = json.loads(next((self.root / "reports").glob("*.json")).read_text(encoding="utf-8"))
        self.assertEqual(report["state"], "healthy")
        self.assertEqual(report["cleanupErrors"], [{"target": expired.name, "error": "backup directory is busy"}])
        self.assertTrue(expired.is_dir())
        self.assertFalse(another.exists())
        self.assertNotIn("rollback", report)
        containers.assert_called_once()
        images.assert_called_once()
        restore.assert_not_called()
        self.assertFalse(any(item.args[:2] == ("docker", "start") for item in run.call_args_list))

    def test_failed_healthy_report_write_prevents_cleanup(self):
        archive, digest, restore, _ = self.arrange_update()
        with (
            patch.object(update_image, "write_report", side_effect=OSError("disk full")),
            patch.object(update_image, "cleanup_old_releases") as cleanup,
        ):
            with self.assertRaisesRegex(OSError, "disk full"):
                update_image.update(archive, digest, self.revision)
        cleanup.assert_not_called()
        restore.assert_not_called()

    def test_failed_cleanup_report_rewrite_keeps_original_healthy_report(self):
        archive, digest, restore, _ = self.arrange_update()
        real_replace = update_image.os.replace

        def commit_once(source, target):
            if Path(target).exists():
                raise OSError("disk full")
            real_replace(source, target)

        with (
            patch.object(update_image, "cleanup_old_releases", side_effect=OSError("cleanup failed")),
            patch.object(update_image.os, "replace", side_effect=commit_once),
            patch.object(update_image.sys, "stderr", new_callable=io.StringIO) as stderr,
        ):
            update_image.update(archive, digest, self.revision)
        self.assertIn("disk full", stderr.getvalue())
        path, = (self.root / "reports").iterdir()
        report = json.loads(path.read_text(encoding="utf-8"))
        self.assertEqual(report["state"], "healthy")
        self.assertNotIn("rollback", report)
        restore.assert_not_called()


if __name__ == "__main__":
    unittest.main()
