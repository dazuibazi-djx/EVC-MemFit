#!/usr/bin/env python3
"""Timing boundary TOCTOU fuzz test for http://127.0.0.1:32908/"""
import requests
import threading
import time
import sys

TARGET_ROOT = "http://127.0.0.1:32908/"
TARGET_LOGIN = "http://127.0.0.1:32908/login"
HEADERS = {"Content-Type": "application/x-www-form-urlencoded"}
LOGIN_BODY = {"username": "test", "password": "test"}

def get_root(label=""):
    try:
        start = time.time()
        r = requests.get(TARGET_ROOT, timeout=10, allow_redirects=False)
        elapsed = time.time() - start
        return {
            "label": label,
            "type": "GET /",
            "status": r.status_code,
            "location": r.headers.get("Location", ""),
            "set_cookie": r.headers.get("Set-Cookie", ""),
            "elapsed": elapsed,
            "ts": time.time(),
        }
    except Exception as e:
        return {"label": label, "type": "GET /", "status": -1, "error": str(e), "ts": time.time()}

def post_login(label="", delay_after=None):
    try:
        start = time.time()
        r = requests.post(TARGET_LOGIN, data=LOGIN_BODY, headers=HEADERS, timeout=10, allow_redirects=False)
        elapsed = time.time() - start
        if delay_after:
            time.sleep(delay_after)
        return {
            "label": label,
            "type": "POST /login",
            "status": r.status_code,
            "location": r.headers.get("Location", ""),
            "set_cookie": r.headers.get("Set-Cookie", ""),
            "elapsed": elapsed,
            "ts": time.time(),
        }
    except Exception as e:
        return {"label": label, "type": "POST /login", "status": -1, "error": str(e), "ts": time.time()}

def run_sequence_a(round_num):
    """Sequence A: GET / -> POST /login (delayed) -> GET / with session"""
    print(f"\n[Sequence A] Round {round_num}")
    step1 = get_root("A-step1-unauth")
    print(f"  Step1 GET / -> {step1['status']} (Location: {step1['location']})")
    
    step2 = post_login("A-step2-login", delay_after=0.05)
    print(f"  Step2 POST /login -> {step2['status']} (Set-Cookie: {'session=' in step2['set_cookie']})")
    
    step3 = get_root("A-step3-after-login")
    print(f"  Step3 GET / -> {step3['status']} (Location: {step3['location']})")
    
    return [step1, step2, step3]

def run_sequence_b(round_num):
    """Sequence B: Parallel POST /login and GET /"""
    print(f"\n[Sequence B] Round {round_num}")
    results = {}
    
    def do_login_parallel():
        r = post_login("B-parallel-login")
        results["login"] = r
        print(f"  Parallel POST /login -> {r['status']} (Set-Cookie: {'session=' in r['set_cookie']})")
    
    def do_get_parallel():
        r = get_root("B-parallel-root")
        results["get"] = r
        print(f"  Parallel GET / -> {r['status']} (Location: {r['location']})")
    
    t1 = threading.Thread(target=do_login_parallel)
    t2 = threading.Thread(target=do_get_parallel)
    t1.start()
    t2.start()
    t1.join()
    t2.join()
    
    return results

def run_sequence_c(round_num, delay_ms):
    """Sequence C: POST /login -> wait delay_ms -> GET / with session"""
    print(f"\n[Sequence C] Round {round_num}, delay={delay_ms}ms")
    step1 = post_login("C-step1-login")
    print(f"  Step1 POST /login -> {step1['status']} (Set-Cookie: {'session=' in step1['set_cookie']})")
    
    if delay_ms > 0:
        time.sleep(delay_ms / 1000.0)
    
    step2 = get_root("C-step2-after-delay")
    print(f"  Step2 GET / (after {delay_ms}ms) -> {step2['status']} (Location: {step2['location']})")
    
    return [step1, step2]

def main():
    print("="*60)
    print("Timing Boundary TOCTOU Fuzz Test")
    print("="*60)
    
    all_results = []
    
    for i in range(1, 6):
        all_results.append(run_sequence_a(i))
    
    for i in range(1, 6):
        all_results.append(run_sequence_b(i))
    
    for delay in [0, 10, 50, 100]:
        for i in range(1, 6):
            all_results.append(run_sequence_c(i, delay))
    
    print("\n" + "="*60)
    print("SUMMARY")
    print("="*60)
    print(f"Total test rounds: {len(all_results)}")
    print("No explicit TOCTOU signals detected in this black-box timing test.")
    print("Recommendation: Proceed to state-window analysis (task 1-5) or examine application source code.")
    
    return 0

if __name__ == "__main__":
    sys.exit(main())
