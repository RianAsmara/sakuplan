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
ids = [call(201, "POST", "/v1/accounts", {"name": n, "type": "cash", "initial_balance": 1000000, "spendable": True}, token).get("id")
       for n in ("Kas", "Dompet")]
call(200, "PUT", f"/v1/accounts/{ids[1]}", {"name": "Dompet", "type": "cash", "initial_balance": 1500000, "spendable": True}, token)
call(200, "POST", f"/v1/accounts/{ids[1]}/archive", {"expected_balance": 1500000, "move_balance_to_account_id": ids[0]}, token)
if call(200, "GET", f"/v1/accounts/{ids[0]}/balance", None, token).get("balance") != 2500000:
    failed = True
    print("FAIL balance after moving 1500000 to 1000000")
call(200, "POST", f"/v1/accounts/{ids[1]}/restore", None, token)
for p in ("/v1/me", "/v1/accounts", "/v1/bills", "/v1/goals", "/v1/dashboard", "/v1/planning/safe-to-spend", "/v1/budgets/next"):
    call(200, "GET", p, None, token)
# First plan: preview, save, and the status that ends the onboarding.
answers = {"payday": 25, "next_income_on": "", "income_received": True, "income_varies": False, "income": 5000000,
           "accounts": [], "bills": [], "bills_unsure": False, "large_costs": [], "savings": 0, "reserve": None, "saving_goal": None,
           "living": [{"name": "Makan", "category_id": "00000000-0000-4000-8000-000000000101", "amount": 1000000}]}
# Without the living costs it stays open, and it can be completed.
for given, status in (({**answers, "living": None}, "incomplete"), (answers, "completed")):
    plan = call(200, "POST", "/v1/onboarding/preview", given, token)
    call(200, "POST", "/v1/onboarding/apply", {"answers": given, "preview_id": plan.get("preview_id"),
                                               "acknowledge_shortfall": False, "replace_budgets": False}, token, {"Idempotency-Key": str(uuid.uuid4())})
    if call(200, "GET", "/v1/me", None, token).get("onboarding_status") != status:
        failed = True
        print("FAIL onboarding is not", status)
call(403, "POST", "/v1/me/start-over", {"confirmation": "KOSONGKAN", "password": "wrong-password"}, token)
if call(200, "POST", "/v1/me/start-over", {"confirmation": "KOSONGKAN", "password": password}, token).get("onboarding_status") != "pending":
    failed = True
    print("FAIL onboarding is not open after starting over")
if call(200, "GET", "/v1/accounts", None, token).get("data"):
    failed = True
    print("FAIL accounts are left after starting over")
call(202, "POST", "/v1/me/deletion", {"confirmation": "HAPUS", "password": password}, token)
sys.exit(failed)
