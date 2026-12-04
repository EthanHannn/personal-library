"""Replace the existing Go library container with a checked image, with rollback.

This is an incremental binary update with optional schema migration. The stopped
prior container and a consistent SQLite backup are kept, and failed updates
restore both the prior container and the pre-migration database backup.
"""

from contextlib import closing, contextmanager
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import time
from urllib.request import urlopen

try:
    import fcntl
except ImportError:  # pragma: no cover - 兼容 Windows 单元测试
    fcntl = None


ROOT = Path("/opt/personal-library")
NAME = "personal-library"
OLD_REVISION = "e8c37c580bc0a563f7f26c82788793c422849db3"
RELEASE_STAMP = r"[0-9]{8}T[0-9]{6}Z"
BACKUP_NAME = re.compile("image-update-" + RELEASE_STAMP)
PREVIOUS_NAME = re.compile(NAME + "-previous-" + RELEASE_STAMP)
RELEASE_IMAGE = re.compile(NAME + r":release-[0-9a-f]{12}")
IMAGE_ID = re.compile(r"sha256:[0-9a-f]{64}")
PINNED_BACKUPS = {"image-update-20261204T045004Z", "image-update-20261204T043748Z"}
PINNED_PREVIOUS = NAME + "-previous-20261204T045004Z"
PINNED_CONTAINER_IDS = {
    "dd7bcc8b489843c25b248148be43ffca2c6ef0109ad9c290f2f9d6c0910103d1",
    "34994b3697cf56a5dd5ac16a5eef833fd0c821d71030fa57e5a12ac0a02d44d2",
}
PINNED_IMAGES = {"personal-library:release-e8c37c580bc0", "personal-library:release-fbaa785614c1"}
ENV = {
    "PORTAL_ALLOWED_USER": "owner",
    "LIBRARY_PUBLIC_URL": "https://library.private.xuexikuaile.fun",
    "PORTAL_AUTH_URL": "https://auth.private.xuexikuaile.fun",
    "PORTAL_PUBLIC_URL": "https://portal.private.xuexikuaile.fun",
}


def run(*args, capture=False):
    result = subprocess.run([str(arg) for arg in args], check=True, text=True,
                            capture_output=capture)
    return result.stdout.strip() if capture else None


def inspect(target):
    return json.loads(run("docker", "inspect", target, capture=True))[0]


def file_hash(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def healthy():
    for _ in range(60):
        container = inspect(NAME)
        if container["State"].get("Health", {}).get("Status") == "healthy":
            try:
                with urlopen("http://127.0.0.1:6870/api/health", timeout=3) as response:
                    if response.status == 200:
                        return
            except OSError:
                pass
        time.sleep(1)
    raise RuntimeError("New library did not become healthy")


def verify_current():
    container = inspect(NAME)
    config, host = container["Config"], container["HostConfig"]
    if (not container["State"]["Running"] or
            container["State"].get("Health", {}).get("Status") != "healthy" or
            config["Labels"].get("org.opencontainers.image.revision") != OLD_REVISION):
        raise ValueError("Expected healthy production Go library at the recorded revision")
    mounts = {item["Destination"]: (item["Source"], item["RW"])
              for item in container["Mounts"]}
    required_mounts = {"/data/library": (str(ROOT / "data"), True),
                       "/data/novels": ("/opt/zhixuan-library/novels", False)}
    secrets_mount = {"/run/secrets/library": (str(ROOT / "secrets"), False)}
    if mounts not in (required_mounts, required_mounts | secrets_mount):
        raise ValueError("Production data mounts differ from the reviewed layout")
    if host["PortBindings"].get("8080/tcp") != [{"HostIp": "127.0.0.1", "HostPort": "6870"}]:
        raise ValueError("Production loopback port differs from the reviewed layout")
    values = set(config["Env"])
    if any(key + "=" + value not in values for key, value in ENV.items()):
        raise ValueError("Production gateway environment differs from the reviewed layout")
    return container


def schema_version(db_path):
    with closing(sqlite3.connect(db_path.resolve().as_uri() + "?mode=ro", uri=True)) as conn:
        return conn.execute("SELECT max(version) FROM schema_migrations").fetchone()[0]


def backup_db(destination):
    destination.parent.mkdir(parents=True, mode=0o700)
    with closing(sqlite3.connect((ROOT / "data/library.db").resolve().as_uri() + "?mode=ro", uri=True)) as source:
        with closing(sqlite3.connect(destination)) as copy:
            source.backup(copy, pages=512, sleep=0.05)
            if copy.execute("PRAGMA quick_check").fetchone()[0] != "ok":
                raise ValueError("SQLite backup quick_check failed")
    destination.chmod(0o600)


def restore_db(backup):
    db_path = ROOT / "data/library.db"
    for suffix in ("-wal", "-shm"):
        db_path.with_name(db_path.name + suffix).unlink(missing_ok=True)
    shutil.copy2(backup, db_path)
    with closing(sqlite3.connect(db_path)) as conn:
        journal = conn.execute("PRAGMA journal_mode=WAL").fetchone()[0]
        if str(journal).lower() != "wal":
            raise ValueError("Restored SQLite database failed to enable WAL mode")
        if conn.execute("PRAGMA quick_check").fetchone()[0] != "ok":
            raise ValueError("Restored SQLite database quick_check failed")
    for path in (db_path, db_path.with_name(db_path.name + "-wal"), db_path.with_name(db_path.name + "-shm")):
        if path.exists():
            if hasattr(os, "chown"):
                os.chown(path, 65532, 65532)
            path.chmod(0o640)


def write_report(path, report):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, temp_name = tempfile.mkstemp(dir=path.parent, prefix=path.name + ".")
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as stream:
            json.dump(report, stream, ensure_ascii=False, indent=2)
            stream.write("\n")
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(temp_name, path)
        if hasattr(os, "O_DIRECTORY"):
            directory_fd = os.open(path.parent, os.O_RDONLY | os.O_DIRECTORY)
            try:
                os.fsync(directory_fd)
            finally:
                os.close(directory_fd)
    finally:
        Path(temp_name).unlink(missing_ok=True)


@contextmanager
def cleanup_step(report, target):
    try:
        yield
    except Exception as error:
        report.setdefault("cleanupErrors", []).append({"target": target, "error": str(error)})


def mount_paths():
    # mountinfo 能识别同一文件系统内的绑定挂载。
    with Path("/proc/self/mountinfo").open(encoding="utf-8", errors="surrogateescape") as stream:
        return {Path(re.sub(r"\\([0-7]{3})", lambda match: chr(int(match[1], 8)), line.split()[4]))
                for line in stream}


def cleanup_backups(report):
    root = ROOT / "backups"
    if root.is_symlink():
        raise ValueError("Unexpected symlink at the backups root")
    mounts = mount_paths()
    resolved_root = root.resolve(strict=True)
    candidates = []
    for path in root.iterdir():
        if not BACKUP_NAME.fullmatch(path.name):
            continue
        with cleanup_step(report, path.name):
            if path.is_symlink() or not path.is_dir():
                continue
            resolved_path = resolved_root / path.name
            if not any(mount == resolved_path or resolved_path in mount.parents for mount in mounts):
                candidates.append(path)
    candidates.sort(reverse=True)
    protected = PINNED_BACKUPS | {Path(report["backup"]).parent.name}
    for path in candidates[2:]:
        if path.name not in protected:
            with cleanup_step(report, path.name):
                shutil.rmtree(path)


def cleanup_containers(report):
    inventory = run("docker", "container", "ls", "--all", "--no-trunc", "--format",
                    "{{.Names}} {{.ID}} {{.State}}", capture=True)
    candidates = []
    for line in inventory.splitlines():
        name, container_id, state = line.split()
        if state == "exited" and PREVIOUS_NAME.fullmatch(name):
            candidates.append((name, container_id))
    protected = {PINNED_PREVIOUS, report["previousContainer"]}
    for name, container_id in sorted(candidates, reverse=True)[1:]:
        if name not in protected and container_id not in PINNED_CONTAINER_IDS:
            with cleanup_step(report, name):
                actual = run("docker", "container", "inspect", "--format", "{{.Name}} {{.State.Status}}",
                             container_id, capture=True)
                if actual != f"/{name} exited":
                    raise ValueError("Container name or state changed before cleanup")
                run("docker", "container", "rm", container_id)


def cleanup_images(report, protected):
    containers = run("docker", "container", "ls", "--all", "--quiet", "--no-trunc", capture=True).splitlines()
    if not containers:
        raise ValueError("Could not enumerate existing containers")
    references = run("docker", "container", "inspect", "--format", "{{.Image}}",
                     *containers, capture=True).splitlines()
    if len(references) != len(containers) or any(
            not IMAGE_ID.fullmatch(image_id) for image_id in references):
        raise ValueError("Could not verify all container image references")
    inventory = run("docker", "image", "ls", "--no-trunc", "--format",
                    "{{.Repository}}:{{.Tag}} {{.ID}}", capture=True)
    images = dict(line.split() for line in inventory.splitlines())
    protected = protected | set(references) | {images[tag] for tag in PINNED_IMAGES if tag in images}
    for tag, image_id in images.items():
        if not RELEASE_IMAGE.fullmatch(tag) or image_id in protected:
            continue
        with cleanup_step(report, tag):
            actual = run("docker", "image", "inspect", "--format", "{{.Id}}", tag, capture=True)
            if not IMAGE_ID.fullmatch(image_id) or actual != image_id:
                raise ValueError("Image tag changed or its identity could not be verified")
            run("docker", "image", "rm", tag)


def cleanup_old_releases(report, container_id, previous_image):
    # 调用方已写入健康报告，且发布锁仍由同一进程持有。
    current = run("docker", "container", "inspect", "--format",
                  '{{.Id}} {{.Image}} {{.State.Running}} '
                  '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}} '
                  '{{index .Config.Labels "org.opencontainers.image.revision"}}', NAME, capture=True)
    current_id, current_image, running, health, revision = current.split()
    if (current_id != container_id or running != "true" or health != "healthy" or
            revision != report["revision"]):
        raise ValueError("Running release no longer matches the verified healthy container")
    with cleanup_step(report, "backups"):
        cleanup_backups(report)
    with cleanup_step(report, "containers"):
        cleanup_containers(report)
    with cleanup_step(report, "images"):
        cleanup_images(report, {current_image, previous_image})


def update(archive, expected_hash, revision):
    if (not re.fullmatch(r"[0-9a-f]{64}", expected_hash) or
            not re.fullmatch(r"[0-9a-f]{40}", revision) or
            archive.stat().st_size > 300 * 1024 * 1024 or
            file_hash(archive) != expected_hash):
        raise ValueError("Image archive identity or size is invalid")
    old = verify_current()
    image = "personal-library:release-" + revision[:12]
    run("docker", "load", "--input", archive)
    if inspect(image)["Config"]["Labels"].get("org.opencontainers.image.revision") != revision:
        raise ValueError("Loaded image revision does not match the reviewed commit")
    archive.unlink(missing_ok=True)
    stamp = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    previous = NAME + "-previous-" + stamp
    report_path = ROOT / "reports" / ("image-update-" + stamp + "-" + revision[:12] + ".json")
    report = {"at": stamp, "oldRevision": OLD_REVISION, "revision": revision,
              "archiveSha256": expected_hash, "previousContainer": previous,
              "backup": str(ROOT / "backups" / ("image-update-" + stamp) / "library.db"),
              "state": "started"}
    stopped = renamed = migrated = False
    try:
        run("docker", "stop", "--time", "30", NAME)
        stopped = True
        backup_db(Path(report["backup"]))
        report["schemaBefore"] = schema_version(ROOT / "data/library.db")
        migrated = True
        run("docker", "run", "--rm", "--read-only", "--memory", "256m", "--cpus", "1",
            "--cap-drop", "ALL", "--security-opt", "no-new-privileges:true",
            "--tmpfs", "/tmp:size=16m,mode=1777",
            "--mount", f"type=bind,src={ROOT / 'data'},dst=/data/library",
            image, "migrate", "--db", "/data/library/library.db")
        report["schemaAfter"] = schema_version(ROOT / "data/library.db")
        run("docker", "rename", NAME, previous)
        renamed = True
        run("docker", "update", "--restart=no", previous)
        args = ["docker", "run", "-d", "--name", NAME, "--restart", "unless-stopped",
                "--read-only", "--memory", "256m", "--cpus", "1", "--pids-limit", "64",
                "--cap-drop", "ALL", "--security-opt", "no-new-privileges:true",
                "--tmpfs", "/tmp:size=16m,mode=1777", "--log-opt", "max-size=10m",
                "--log-opt", "max-file=3", "-p", "127.0.0.1:6870:8080",
                "--mount", f"type=bind,src={ROOT / 'data'},dst=/data/library",
                "--mount", "type=bind,src=/opt/zhixuan-library/novels,dst=/data/novels,readonly"]
        if (ROOT / "secrets").is_dir():
            args.extend(["--mount", f"type=bind,src={ROOT / 'secrets'},dst=/run/secrets/library,readonly"])
        for key, value in ENV.items():
            args.extend(["-e", key + "=" + value])
        container_id = run(*args, image, capture=True)
        healthy()
        if inspect(NAME)["Config"]["Labels"].get("org.opencontainers.image.revision") != revision:
            raise ValueError("Running container revision does not match the reviewed commit")
        report["state"] = "healthy"
    except BaseException as error:
        report["state"] = "failed"
        report["error"] = str(error)
        try:
            if renamed and run("docker", "ps", "-aq", "--filter", f"name=^/{NAME}$", capture=True):
                run("docker", "rm", "-f", NAME)
            if migrated:
                restore_db(Path(report["backup"]))
            if renamed:
                run("docker", "rename", previous, NAME)
            if stopped:
                run("docker", "update", "--restart=unless-stopped", NAME)
                run("docker", "start", NAME)
                healthy()
            report["rollback"] = "prior container and database healthy" if migrated else "prior container healthy"
        except BaseException as rollback_error:
            report["rollback"] = "failed: " + str(rollback_error)
        raise
    finally:
        write_report(report_path, report)
        print(json.dumps({"state": report["state"], "report": str(report_path),
                          "rollback": report.get("rollback")}, ensure_ascii=False), flush=True)

    if report["state"] == "healthy":
        with cleanup_step(report, "post-release verification"):
            cleanup_old_releases(report, container_id, old["Image"])
        if report.get("cleanupErrors"):
            try:
                write_report(report_path, report)
            except Exception as error:
                print(json.dumps({"reportWriteError": str(error), "cleanupErrors": report["cleanupErrors"]},
                                 ensure_ascii=False), file=sys.stderr, flush=True)


if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("Usage: update_image.py <image.tar> <sha256> <revision>")
    with open("/var/lock/personal-library-release.lock", "w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        update(Path(sys.argv[1]), sys.argv[2], sys.argv[3])
