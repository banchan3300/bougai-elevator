"""配る形（zip と release.json）を作る。make_dist.bat から動かす（ダウンロードも公開もしない）"""
import hashlib, json, os, shutil, subprocess, sys, traceback, zipfile
from datetime import datetime
from pathlib import Path

SRC = Path(__file__).resolve().parent
ROOT = SRC.parent
WORK = ROOT / "_work"
OUT = WORK / "BougaiElevator"
PUB = ROOT / "公開用"
MINE = ROOT / "自分用" / "BougaiElevator"
SITE = Path(sys.prefix) / "Lib" / "site-packages"
LOG = open(ROOT / "make_log.txt", "w", encoding="utf-8")


def log(*a):
    s = " ".join(map(str, a))
    LOG.write(s + "\n")
    LOG.flush()
    print(s.encode("ascii", "replace").decode())


def listener():
    """TikTok とつなぐ部品。材料が同じなら前に作ったものを使う"""
    packs = sorted(p.name for p in SITE.glob("*.dist-info"))
    key = hashlib.sha256(((SRC / "listener_main.py").read_text(encoding="utf-8") + "|".join(packs) + sys.version).encode()).hexdigest()
    d, mark = WORK / "d" / "tiktok-listener", WORK / "listener.key"
    if (d / "tiktok-listener.exe").exists() and mark.exists() and mark.read_text() == key:
        log("listener: reuse")
        return d
    shutil.rmtree(WORK, ignore_errors=True)
    WORK.mkdir(exist_ok=True)
    cmd = [sys.executable, "-m", "PyInstaller", str(SRC / "listener_main.py"), "--name", "tiktok-listener", "--onedir", "--console",
           "--noconfirm", "--clean", "--distpath", str(WORK / "d"), "--workpath", str(WORK / "b"), "--specpath", str(WORK),
           "--exclude-module", "webview", "--exclude-module", "tkinter", "--exclude-module", "PyInstaller"]
    for p in ("TikTokLive", "TikTokLiveProto", "betterproto2", "EulerApiSdk"):
        cmd += ["--collect-all", p]
    r = subprocess.run(cmd, stdout=LOG, stderr=subprocess.STDOUT, cwd=WORK)
    if r.returncode:
        raise RuntimeError("PyInstaller " + str(r.returncode))
    mark.write_text(key)
    return d


def main():
    ver = (SRC / "version.txt").read_text(encoding="utf-8").strip()
    log("version", ver)
    WORK.mkdir(exist_ok=True)
    d = listener()
    shutil.rmtree(OUT, ignore_errors=True)
    OUT.mkdir()
    shutil.copytree(d, OUT / "tiktok")
    shutil.copy2(SRC / "listener.py", OUT / "tiktok")
    env = {k: v for k, v in os.environ.items() if not k.startswith("PYTHON")}
    exe = str(OUT / "tiktok" / "tiktok-listener.exe")
    r = subprocess.run([exe, "--check"], capture_output=True, text=True, encoding="utf-8", timeout=120, env=env, cwd=OUT)
    log("check:", r.returncode, r.stdout.strip(), r.stderr[-1500:])
    if "CHECK OK" not in r.stdout:
        raise RuntimeError("check")
    shutil.copy2(SRC / "bin" / "BougaiElevator.exe", OUT)
    r = subprocess.run([str(OUT / "BougaiElevator.exe"), "--version"], capture_output=True, text=True, timeout=30)
    if r.stdout.strip() != ver:
        raise RuntimeError("version " + r.stdout)
    built = datetime.now().astimezone().isoformat(timespec="seconds")
    (OUT / "build_info.json").write_text(json.dumps({"build_id": ver, "built_at": built}), encoding="utf-8")
    shutil.copy2(SRC / "使い方_配布用.txt", OUT / "使い方.txt")
    shutil.copytree(SRC, OUT / "src", ignore=shutil.ignore_patterns("__pycache__", "bin"))
    lic = OUT / "licenses"
    lic.mkdir()
    for info in sorted(SITE.glob("*.dist-info")):
        for f in info.rglob("*"):
            if f.is_file() and any(w in f.name.upper() for w in ("LICEN", "COPYING", "NOTICE")):
                shutil.copy2(f, lic / (info.name.replace(".dist-info", "") + "_" + f.name + ("" if f.suffix else ".txt")))
    py = Path(sys.base_prefix) / "LICENSE.txt"
    if py.exists():
        shutil.copy2(py, lic / "Python_LICENSE.txt")
    shutil.copy2(SRC / "GO_LICENSE.txt", lic / "Go_LICENSE.txt")
    shutil.copy2(next(SITE.glob("tiktoklive-*.dist-info/licenses/LICENSE")), OUT / "LICENSE.txt")
    # 作った人のWindowsの名前や、公開しない言葉が入っていないか調べる
    words = [os.environ.get("USERNAME", "")]
    ng = ROOT / "公開しない言葉.txt"
    if ng.exists():
        words += ng.read_text(encoding="utf-8").split()
    words = [w.encode("utf-8") for w in words if w]
    for f in OUT.rglob("*"):
        if f.is_file() and any(w in f.read_bytes() for w in words):
            raise RuntimeError("name found: " + str(f.relative_to(OUT)))
    if (OUT / "game").exists() or (OUT / "first").exists():
        raise RuntimeError("game or first")
    # 受け取ったギフト一覧の確認（ネットにつながらなくても、ここでは止めない）
    try:
        r = subprocess.run([exe, "--gifts"], capture_output=True, text=True, encoding="utf-8", timeout=90, env=env, cwd=OUT)
        j = json.loads(r.stdout.strip().splitlines()[-1])["data"]
        log("gifts:", len(j["list"]), j.get("error", ""), "|".join(f"{g['name']}={g['coins']}" for g in j["list"][:5]))
    except Exception as e:
        log("gifts: skip", type(e).__name__)
    PUB.mkdir(exist_ok=True)
    z, tmp = PUB / "bougai-elevator.zip", PUB / "new.tmp"
    with zipfile.ZipFile(tmp, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as out:
        for f in sorted(OUT.rglob("*")):
            if f.is_file():
                out.write(f, Path("BougaiElevator") / f.relative_to(OUT))
    (PUB / "release.json").unlink(missing_ok=True)
    os.replace(tmp, z)
    rel = {"build_id": ver, "built_at": built, "zip": z.name, "sha256": hashlib.sha256(z.read_bytes()).hexdigest(),
           "notes": (SRC / "notes.txt").read_text(encoding="utf-8").strip()}
    (PUB / "r.tmp").write_text(json.dumps(rel, ensure_ascii=False, indent=1), encoding="utf-8")
    os.replace(PUB / "r.tmp", PUB / "release.json")
    log("zip:", z.stat().st_size, rel["sha256"][:12])
    # 自分用：最初の1回だけ置く。あとは公開用フォルダから自動で新しくなる
    if not (MINE / "BougaiElevator.exe").exists():
        shutil.copytree(OUT, MINE, dirs_exist_ok=True)
        (MINE / "update_source.txt").write_text(str(PUB), encoding="utf-8")
        log("mine: placed")
    log("ALL DONE")


try:
    main()
except Exception:
    log(traceback.format_exc())
    log("FAILED")
    sys.exit(1)
