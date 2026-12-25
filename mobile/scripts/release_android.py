#!/usr/bin/env python3
"""Publishes the committed app (HEAD) to the staging server.

  python3 mobile/scripts/release_android.py            # checks, then an update; builds an APK when native code changed
  python3 mobile/scripts/release_android.py --apk      # also build a new APK for the download page
  python3 mobile/scripts/release_android.py --no-upload

Installed apps fetch updates themselves. An update only reaches apps with the same native build (runtime version =
fingerprint); after a native change people need the new APK from the download page.
Keys live outside the repository, in ~/.sakuplan-keys. Losing them means nobody can be updated without reinstalling.
"""
import argparse, base64, datetime, hashlib, json, os, pathlib, re, shutil, subprocess, sys, uuid

ROOT = pathlib.Path(__file__).resolve().parents[2]
KEYS = pathlib.Path.home() / ".sakuplan-keys"
WORK = pathlib.Path.home() / ".cache/sakuplan-release"
HOST, REMOTE = "noto-staging", "sakuplan/public"
BOUNDARY = "sakuplan"

def run(*cmd, cwd=None, env=None, capture=False, log=None):
    out = subprocess.PIPE if capture else (open(log, "w") if log else None)
    done = subprocess.run(cmd, cwd=cwd, env=env, stdout=out, stderr=subprocess.STDOUT if log else None, text=True)
    if done.returncode:
        sys.exit(f"FAILED ({done.returncode}): {' '.join(map(str, cmd))[:200]}" + (f"\nlog: {log}" if log else ""))
    return done.stdout.strip() if capture else ""

def digest(data, algorithm="sha256"):
    return hashlib.new(algorithm, data).digest()

def b64url(raw):
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode()

def build_apk(app, env, version_code, runtime):
    run("npx", "expo", "prebuild", "--platform", "android", "--clean", "--no-install", cwd=app, env=env)
    gradle = app / "android/app/build.gradle"
    text = gradle.read_text()
    text, n = re.subn(r"versionCode \d+", f"versionCode {version_code}", text)
    text, m = re.subn(r'versionName "[^"]*"', f'versionName "1.0.{version_code}"', text)
    # The template signs releases with the public debug key.
    old = "            signingConfig signingConfigs.debug\n            def enableShrinkResources"
    if n != 1 or m != 1 or text.count(old) != 1:
        sys.exit("android/app/build.gradle does not look as expected; check the version and signing edits")
    text = text.replace(old, old.replace("signingConfigs.debug", "signingConfigs.release"))
    text = text.replace("    signingConfigs {\n", """    signingConfigs {
        release {
            storeFile file(System.getenv('SAKUPLAN_KEYSTORE'))
            storePassword System.getenv('SAKUPLAN_KEYSTORE_PASSWORD')
            keyAlias 'sakuplan'
            keyPassword System.getenv('SAKUPLAN_KEYSTORE_PASSWORD')
        }
""", 1)
    gradle.write_text(text)
    secret = (KEYS / "release.password").read_text().strip()
    log = WORK / "gradle.log"
    print(f"== gradle (log: {log})", flush=True)
    # The daemon would keep the key password in its environment.
    run("./gradlew", "assembleRelease", "--no-daemon", "--console=plain",
        # The template's 512 MB of metaspace is too little for this many modules: the build hangs.
        "-Dorg.gradle.jvmargs=-Xmx4g -XX:MaxMetaspaceSize=2g", "-PreactNativeArchitectures=arm64-v8a,armeabi-v7a",
        cwd=app / "android", log=log,
        env={**env, "SAKUPLAN_KEYSTORE": str(KEYS / "release.jks"), "SAKUPLAN_KEYSTORE_PASSWORD": secret})
    apk = app / "android/app/build/outputs/apk/release/app-release.apk"
    embedded = run("unzip", "-p", apk, "assets/fingerprint", capture=True)
    if embedded != runtime:
        sys.exit(f"the APK has runtime version {embedded}, but the update has {runtime}: it would never be updated")
    tools = sorted((pathlib.Path(env["ANDROID_HOME"]) / "build-tools").iterdir())[-1]
    certs = run(tools / "apksigner", "verify", "--print-certs", apk, capture=True)
    if "CN=SakuPlan" not in certs:
        sys.exit("the APK is not signed with the SakuPlan key")
    return apk

def write_update(app, env, runtime, origin, public):
    run("npx", "expo", "export", "--platform", "android", "--output-dir", "dist", "--clear", cwd=app, env=env)
    dist = app / "dist"
    meta = json.loads((dist / "metadata.json").read_text())["fileMetadata"]["android"]
    config = json.loads(run("npx", "expo", "config", "--type", "public", "--json", cwd=app, env=env, capture=True))
    assets_dir = public / "app/assets"
    assets_dir.mkdir(parents=True, exist_ok=True)
    types = {"png": "image/png", "jpg": "image/jpeg", "ttf": "font/ttf", "otf": "font/otf", "json": "application/json"}

    def asset(path, extension=None):
        data = (dist / path).read_bytes()
        name = digest(data).hex()
        (assets_dir / name).write_bytes(data)
        out = {"hash": b64url(digest(data)), "key": digest(data, "md5").hex(), "url": f"{origin}/app/assets/{name}",
               "contentType": types.get(extension, "application/octet-stream") if extension else "application/javascript"}
        return {**out, "fileExtension": "." + extension} if extension else out

    launch = asset(meta["bundle"])
    assets = [asset(a["path"], a["ext"]) for a in meta["assets"]]
    created = datetime.datetime.now(datetime.timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")
    body = json.dumps({"id": str(uuid.uuid4()), "createdAt": created, "runtimeVersion": runtime, "launchAsset": launch,
                       "assets": assets, "metadata": {}, "extra": {"expoClient": config}}, separators=(",", ":"))
    signed = subprocess.run(["openssl", "dgst", "-sha256", "-sign", KEYS / "updates/private-key.pem"],
                            input=body.encode(), capture_output=True, check=True).stdout
    signature = f'sig="{base64.b64encode(signed).decode()}", keyid="main"'
    part = "\r\n".join([f"--{BOUNDARY}", 'content-disposition: form-data; name="manifest"', "content-type: application/json",
                        f"expo-signature: {signature}", "", body, f"--{BOUNDARY}--", ""])
    target = public / "app" / runtime
    target.mkdir(parents=True, exist_ok=True)
    (target / "manifest").write_bytes(part.encode())

def write_page(public, apk, version, sha):
    folder = public / "unduh"
    folder.mkdir(parents=True, exist_ok=True)
    shutil.copy(apk, folder / f"sakuplan-{version}.apk")
    size = round(apk.stat().st_size / 1e6)
    page = (ROOT / "mobile/scripts/unduh.html").read_text()
    for key, value in {"@VERSION@": version, "@SIZE@": str(size), "@SHA@": sha}.items():
        page = page.replace(key, value)
    (folder / "index.html").write_text(page)

def main():
    args = argparse.ArgumentParser()
    args.add_argument("--apk", action="store_true")
    args.add_argument("--no-upload", action="store_true")
    args = args.parse_args()
    commit = run("git", "rev-parse", "HEAD", cwd=ROOT, capture=True)
    count = int(run("git", "rev-list", "--count", "HEAD", cwd=ROOT, capture=True))
    WORK.mkdir(parents=True, exist_ok=True)
    src, app = WORK / "src", WORK / "src/mobile"
    if not src.exists():
        run("git", "clone", "-q", ROOT, src)
    run("git", "fetch", "-q", "origin", commit, cwd=src)
    run("git", "checkout", "-q", "--force", "--detach", commit, cwd=src)
    lock = (app / "package-lock.json").read_bytes()
    stamp = WORK / "installed"
    if not stamp.exists() or stamp.read_text() != digest(lock).hex():
        run("npm", "ci", "--no-audit", "--no-fund", "--loglevel=error", cwd=app)
        stamp.write_text(digest(lock).hex())
    origin = re.match(r"https://[^/]+", json.loads((app / "app.json").read_text())["expo"]["updates"]["url"]).group()
    env = {k: v for k, v in os.environ.items() if not k.startswith("EXPO_PUBLIC_")}
    env.update(NODE_ENV="production", EXPO_PUBLIC_API_URL=origin, EXPO_NO_TELEMETRY="1", CI="1")
    env.setdefault("ANDROID_HOME", str(pathlib.Path.home() / "Android/sdk"))

    print(f"== checks on {commit[:7]}", flush=True)
    plain = {k: v for k, v in os.environ.items() if not k.startswith("EXPO_PUBLIC_")}
    checks = {name: subprocess.Popen(cmd, cwd=app, env=plain, stdout=open(WORK / f"{name}.log", "w"), stderr=subprocess.STDOUT)
              for name, cmd in {"tsc": ["npx", "tsc", "--noEmit"], "lint": ["npx", "expo", "lint"], "jest": ["npx", "jest"]}.items()}
    failed = [name for name, p in checks.items() if p.wait()]
    if failed:
        sys.exit(f"FAILED checks: {failed} (logs in {WORK})")

    resolved = run("npx", "expo-updates", "runtimeversion:resolve", "--platform", "android", cwd=app, env=env, capture=True)
    runtime = json.loads(resolved[resolved.index("{"):])["runtimeVersion"]
    known = args.no_upload or not subprocess.run(
        ["ssh", "-o", "BatchMode=yes", HOST, f"test -e {REMOTE}/app/{runtime}/manifest"]).returncode
    public = WORK / "public"
    if public.exists():
        public.rename(WORK / f"public.{int(datetime.datetime.now().timestamp())}")
    if args.apk or not known:
        # Before the update is created: an app ignores updates older than the build it came with.
        apk = build_apk(app, env, count, runtime)
        write_page(public, apk, f"1.0.{count}", digest(apk.read_bytes()).hex())
    write_update(app, env, runtime, origin, public)
    print(f"== runtime {runtime}, version 1.0.{count}")
    if args.no_upload:
        return print(f"not uploaded: {public}")
    # Assets first, manifests last: a manifest never points at a file that is not there yet.
    for step in (["--exclude=manifest", "--exclude=index.html"], []):
        run("rsync", "-rt", "--chmod=D755,F644", "--delay-updates", *step, f"{public}/", f"{HOST}:{REMOTE}/")
    print(f"published {commit[:7]} to {origin}/unduh/")

main()
