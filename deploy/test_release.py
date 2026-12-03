import hashlib
from contextlib import closing
import io
import json
from pathlib import Path
import sqlite3
import tarfile
import tempfile
import unittest
from unittest.mock import patch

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
                 patch.object(update_image, "healthy", side_effect=fake_healthy):
                with self.assertRaises(RuntimeError):
                    update_image.update(archive, digest, new_rev)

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


if __name__ == "__main__":
    unittest.main()
