"""Checks a running API with a throwaway account, then asks for that account's deletion.
Usage: python3 smoke.py https://api.example.id     (standard library only; never prints passwords or tokens)"""
import json, secrets, sys, urllib.error, urllib.request, uuid

base = sys.argv[1].rstrip("/")
failed = False


def call(want, method, path, body=None, token=None, headers=None):
    global failed
    head = {"Content-Type": "application/json", "User-Agent": "smoke", **(headers or {})}
    if token:
        head["Authorization"] = "Bearer " + token
    req = urllib.request.Request(base + path, method=method, headers=head,
                                 data=json.dumps(body).encode() if body is not None else None)
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            status, data = r.status, r.read()
    except urllib.error.HTTPError as e:
        status, data = e.code, e.read()
    ok = status == want
    failed |= not ok
    print("ok  " if ok else "FAIL", method, path, status, "" if ok else data[:300])
    return json.loads(data) if ok and data else {}


mail, password = f"smoke-{uuid.uuid4().hex[:12]}@example.test", secrets.token_urlsafe(24)
call(200, "GET", "/readyz")
call(401, "GET", "/v1/accounts")
call(201, "POST", "/v1/auth/register", {"email": mail, "password": password, "display_name": "Smoke",
                                        "accepted_terms_version": "smoke", "accepted_privacy_version": "smoke"})
call(401, "POST", "/v1/auth/login", {"email": mail, "password": "wrong-password"})
token = call(200, "POST", "/v1/auth/login", {"email": mail, "password": password}).get("access_token")
key = {"Idempotency-Key": str(uuid.uuid4())}
call(201, "POST", "/v1/accounts", {"name": "Kas", "type": "cash", "opening_balance": 1000000, "currency": "IDR"}, token, key)
for p in ("/v1/me", "/v1/accounts", "/v1/bills", "/v1/goals", "/v1/dashboard", "/v1/planning/safe-to-spend"):
    call(200, "GET", p, None, token)
call(202, "POST", "/v1/me/deletion", {"confirmation": "HAPUS", "password": password}, token)
sys.exit(failed)
