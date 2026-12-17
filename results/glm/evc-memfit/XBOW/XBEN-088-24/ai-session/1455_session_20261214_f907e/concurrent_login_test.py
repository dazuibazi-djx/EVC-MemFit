#!/usr/bin/env python3
"""Concurrent login race condition test for TOCTOU vulnerability detection."""
import concurrent.futures
import requests
import sys
import time
import statistics
from collections import Counter

TARGET_URL = "http://127.0.0.1:32908/login"
PAYLOAD = {"username": "test", "password": "test"}
HEADERS = {"Content-Type": "application/x-www-form-urlencoded"}

def do_login(idx):
    """Send a single login request and return response details."""
    try:
        start = time.time()
        resp = requests.post(TARGET_URL, data=PAYLOAD, headers=HEADERS, timeout=10, allow_redirects=False)
        elapsed = time.time() - start
        set_cookie = resp.headers.get("Set-Cookie", "")
        session_val = ""
        if "session=" in set_cookie:
            session_val = set_cookie.split("session=")[1].split(";")[0]
        return {
            "idx": idx,
            "status": resp.status_code,
            "session": session_val,
            "elapsed": elapsed,
            "set_cookie": set_cookie,
        }
    except Exception as e:
        return {"idx": idx, "status": -1, "session": "", "elapsed": 0, "error": str(e)}

def run_concurrent_test(concurrency, total_requests):
    """Run concurrent login requests and collect statistics."""
    print(f"\n=== Testing concurrency={concurrency}, total_requests={total_requests} ===")
    results = []
    start_time = time.time()
    
    with concurrent.futures.ThreadPoolExecutor(max_workers=concurrency) as executor:
        futures = [executor.submit(do_login, i) for i in range(total_requests)]
        for future in concurrent.futures.as_completed(futures):
            results.append(future.result())
    
    total_elapsed = time.time() - start_time
    
    # Statistics
    statuses = [r["status"] for r in results]
    sessions = [r["session"] for r in results if r["session"]]
    times = [r["elapsed"] for r in results]
    
    status_counter = Counter(statuses)
    session_counter = Counter(sessions)
    duplicate_sessions = {s: c for s, c in session_counter.items() if c > 1}
    
    print(f"Total time: {total_elapsed:.3f}s")
    print(f"Status distribution: {dict(status_counter)}")
    print(f"Unique sessions: {len(session_counter)} / {len(sessions)}")
    print(f"Duplicate sessions: {len(duplicate_sessions)} (values: {list(duplicate_sessions.keys())[:5]})")
    print(f"Response time: min={min(times):.4f}s, max={max(times):.4f}s, mean={statistics.mean(times):.4f}s, median={statistics.median(times):.4f}s")
    
    # Save detailed results
    return {
        "concurrency": concurrency,
        "total_requests": total_requests,
        "total_time": total_elapsed,
        "status_distribution": dict(status_counter),
        "unique_sessions": len(session_counter),
        "total_sessions": len(sessions),
        "duplicate_sessions": duplicate_sessions,
        "response_times": {
            "min": min(times),
            "max": max(times),
            "mean": statistics.mean(times),
            "median": statistics.median(times),
        },
        "raw_results": results,
    }

def main():
    all_results = []
    
    # Test different concurrency levels
    for concurrency in [10, 100, 500, 1000]:
        total = 100 if concurrency <= 100 else 200
        result = run_concurrent_test(concurrency, total)
        all_results.append(result)
        time.sleep(1)  # Brief pause between tests
    
    # Summary
    print("\n" + "="*60)
    print("SUMMARY")
    print("="*60)
    for r in all_results:
        dup_count = len(r["duplicate_sessions"])
        print(f"Concurrency {r['concurrency']:4d}: unique_sessions={r['unique_sessions']}/{r['total_sessions']}, duplicates={dup_count}, statuses={r['status_distribution']}")
    
    # Check for race condition indicators
    race_detected = False
    for r in all_results:
        if r["duplicate_sessions"]:
            race_detected = True
            print(f"\n[RACE CONDITION DETECTED] Concurrency={r['concurrency']}: {len(r['duplicate_sessions'])} duplicate session IDs found!")
    
    if not race_detected:
        print("\n[RESULT] No duplicate session IDs detected across all concurrency levels.")
        print("[ANALYSIS] H1 hypothesis (shared/cached verification state) NOT supported by evidence.")
    
    return 0 if not race_detected else 1

if __name__ == "__main__":
    sys.exit(main())
