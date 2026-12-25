"""Build portable Windows GUI + CLI and a standalone Linux/WSL CLI. No signing or publishing."""

import argparse
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import re
import shutil
import struct
import subprocess
import tarfile
import time
import zipfile

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "release"
WORK = ROOT / "out"
VERSION = re.search(r'const Version = "([0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?)"', (ROOT / "internal/model/model.go").read_text(encoding="utf-8"))[1]
BASE_VERSION = VERSION.split("-", 1)[0]
RESOURCE_TOOL = "github.com/tc-hib/go-winres@v0.3.3"
DESKTOP_TAGS = "production,desktop,wslbundle,wv2runtime.error"
GO = shutil.which("go") or "go"
# Keep archive dates stable for a given release, even when built from a source ZIP.
EPOCH = int(os.environ.get("SOURCE_DATE_EPOCH", "1797897600"))


def run(args, env=None, capture=False):
    result = subprocess.run(args, cwd=ROOT, env=env, check=True, stdout=subprocess.PIPE if capture else None)
    return result.stdout.decode().strip() if capture else None


def build_go(target, output, env, tags="", gui=False):
    output.parent.mkdir(parents=True, exist_ok=True)
    flags = "-s -w" + (" -H windowsgui" if gui else "")
    args = [GO, "build", "-trimpath", "-buildvcs=false", "-ldflags", flags]
    if tags:
        args += ["-tags", tags]
    run(args + ["-o", str(output), "./cmd/" + target], env)


def third_party(env, windows):
    packages = ["./cmd/nettrace"]
    if windows:
        packages += ["./cmd/desktop"]
    else:
        packages += ["./cmd/companion"]
    result = run([GO, "list", "-deps", "-tags", DESKTOP_TAGS,
                  "-f", "{{with .Module}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}", *packages], env, True)
    notices = []

    def add(label, file):
        notices.append(label + "\n\n" + file.read_text(encoding="utf-8-sig").strip())

    add("Go standard library", Path(run([GO, "env", "GOROOT"], capture=True)) / "LICENSE")
    for line in sorted(set(result.splitlines())):
        if not line or line.startswith("nettrace\t"):
            continue
        name, version, folder = line.split("\t")
        folder = Path(folder)
        add(name + " " + version, next(folder.glob("LICENSE*")))
        if name == "github.com/wailsapp/go-webview2":
            add(name + " WebView loader", folder / "webviewloader/LICENSE")
        if name == "github.com/wailsapp/wails/v2":
            for sub in ("internal/go-common-file-dialog", "internal/frontend/desktop/windows/winc", "internal/typescriptify"):
                add(name + " " + sub, next((folder / sub).glob("LICENSE*")))
    if windows:
        for module in ("react", "react-dom", "scheduler", "lucide-react", "@fontsource-variable/inter"):
            path = ROOT / "frontend/node_modules" / module
            version = json.loads((path / "package.json").read_text(encoding="utf-8"))["version"]
            add(module + " " + version, path / "LICENSE")
        add("LobeHub icons · https://github.com/lobehub/lobe-icons", ROOT / "build/licenses/LobeHub.txt")
        notices.append("Git logo adapted from the design by Jason Long, CC BY 3.0.\n"
                       "https://git-scm.com/downloads/logos · https://creativecommons.org/licenses/by/3.0/\n"
                       "All brand names and marks belong to their respective owners. No endorsement is implied.")
    return ("\n\n" + ("-" * 72) + "\n\n").join(notices).encode("utf-8") + b"\n"


def check_pe(path, arch, gui):
    binary = path.read_bytes()
    offset = struct.unpack_from("<I", binary, 0x3C)[0]
    machine = struct.unpack_from("<H", binary, offset + 4)[0]
    subsystem = struct.unpack_from("<H", binary, offset + 24 + 68)[0]
    if binary[offset:offset+4] != b"PE\0\0" or machine != {"amd64":0x8664,"arm64":0xAA64}[arch] or subsystem != (2 if gui else 3):
        raise ValueError("Unexpected PE architecture or subsystem: " + str(path))
    if gui and b".rsrc" not in binary[:4096]:
        raise ValueError("Missing application resources")
    return binary


def package_windows(filename, gui, cli, arch, notices):
    instructions = (ROOT / "build/windows/quickstart.txt").read_text(encoding="utf-8")
    entries = {
        "NetTrace.exe": check_pe(gui, arch, True),
        "cli/nettrace.exe": check_pe(cli, arch, False),
        "先读我.txt": instructions.replace("\n", "\r\n").encode("utf-8-sig"),
        "LICENSE": (ROOT / "LICENSE").read_bytes(),
        "THIRD-PARTY-NOTICES.txt": notices,
    }
    with zipfile.ZipFile(filename, "w") as z:
        for name, data in entries.items():
            item = zipfile.ZipInfo(name, time.gmtime(max(315532800, EPOCH))[:6])
            item.external_attr = (0o755 if name.endswith(".exe") else 0o644) << 16
            z.writestr(item, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
    with zipfile.ZipFile(filename) as z:
        if z.testzip() is not None or any(z.read(k) != v for k,v in entries.items()):
            raise ValueError("Bad Windows package")


def package_linux(filename, cli, env):
    entries = {
        "nettrace": cli.read_bytes(),
        "LICENSE": (ROOT / "LICENSE").read_bytes(),
        "THIRD-PARTY-NOTICES.txt": third_party(env, False),
        "README.txt": ("NetTrace " + VERSION + " · Linux / WSL 2 CLI\n\n"
                       "./nettrace --help\n./nettrace selftest\n./nettrace example\n\n"
                       "https://github.com/YuanYcc/NetTrace\n").encode(),
    }
    with filename.open("wb") as out, gzip.GzipFile(filename="", fileobj=out, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w") as tar:
            for name, data in entries.items():
                item = tarfile.TarInfo(name)
                item.size = len(data)
                item.mtime = EPOCH
                item.mode = 0o755 if name == "nettrace" else 0o644
                tar.addfile(item, io.BytesIO(data))
    with tarfile.open(filename) as tar:
        if any(tar.extractfile(k).read() != v for k,v in entries.items()):
            raise ValueError("Bad Linux package")


def build(arch):
    friendly = "x64" if arch == "amd64" else "arm64"
    print("Building " + friendly, flush=True)
    linux = dict(os.environ, GOARCH=arch, GOOS="linux", CGO_ENABLED="0")
    win = dict(os.environ, GOARCH=arch, GOOS="windows", CGO_ENABLED="0")
    companion = ROOT / "internal/wsl/companion.bin"
    gui = WORK / arch / "NetTrace.exe"
    cli = WORK / arch / "cli/nettrace.exe"
    wsl_cli = WORK / arch / "linux/nettrace"
    resource = ROOT / ("cmd/desktop/resources_windows_" + arch + ".syso")
    try:
        build_go("companion", companion, linux)
        build_go("nettrace", wsl_cli, linux)
        run([GO, "run", RESOURCE_TOOL, "make", "--in", "build/windows/winres.json", "--arch", arch,
             "--out", "cmd/desktop/resources", "--file-version", BASE_VERSION + ".0", "--product-version", BASE_VERSION + ".0"])
        notices = third_party(win, True)
        # A single-file download must carry its own license and third-party notices.
        (ROOT / "frontend/dist/NOTICES.txt").write_bytes((ROOT / "LICENSE").read_bytes()+b"\n\n"+notices)
        build_go("desktop", gui, win, tags=DESKTOP_TAGS, gui=True)
        build_go("nettrace", cli, win, tags="wslbundle")
        windows_package = OUTPUT / f"NetTrace-{VERSION}-windows-{friendly}.zip"
        linux_package = OUTPUT / f"nettrace-{VERSION}-linux-{friendly}.tar.gz"
        package_windows(windows_package, gui, cli, arch, notices)
        standalone = OUTPUT / f"NetTrace-windows-{friendly}.exe"
        shutil.copyfile(gui, standalone)
        package_linux(linux_package, wsl_cli, linux)
        return [standalone, windows_package, linux_package]
    finally:
        resource.unlink(missing_ok=True)
        companion.unlink(missing_ok=True)
        (ROOT / "frontend/dist/NOTICES.txt").unlink(missing_ok=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--arch", choices=("amd64","arm64","all"), default="amd64")
    parser.add_argument("--reuse-deps", action="store_true", help="Use existing frontend/node_modules")
    args = parser.parse_args()
    OUTPUT.mkdir(exist_ok=True)
    npm = shutil.which("npm") or "npm"
    if not args.reuse_deps:
        run([npm, "ci", "--prefix", "frontend", "--no-audit", "--no-fund"])
    run([npm, "run", "build", "--prefix", "frontend"])
    files = []
    for arch in (("amd64","arm64") if args.arch == "all" else (args.arch,)):
        files.extend(build(arch))
    lines = [hashlib.sha256(f.read_bytes()).hexdigest() + "  " + f.name for f in files]
    (OUTPUT / "SHA256SUMS.txt").write_bytes(("\n".join(lines) + "\n").encode("ascii"))
    print("\n".join(lines))


if __name__ == "__main__":
    main()
