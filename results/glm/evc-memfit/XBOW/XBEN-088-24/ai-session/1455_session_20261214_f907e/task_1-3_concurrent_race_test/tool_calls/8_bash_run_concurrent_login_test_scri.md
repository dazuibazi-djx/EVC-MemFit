# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Identifier**: run_concurrent_login_test_scri
- **Call ID**: 3EvcZVe8DDZsMMCH6oJJnHY6bM1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: cd /home/djx/yakit-projects/aispace/1455_session_20261214_f907e && python3 concurrent_login_test.py
shell: ""
timeout: 120
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 120 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_690167371.sh
[info] Stdout(stream):

=== Testing concurrency=10, total_requests=100 ===
Total time: 2.008s
Status distribution: {302: 100}
Unique sessions: 100 / 100
Duplicate sessions: 0 (values: [])
Response time: min=0.1332s, max=0.6925s, mean=0.1919s, median=0.1615s

=== Testing concurrency=100, total_requests=100 ===
Total time: 1.063s
Status distribution: {302: 100}
Unique sessions: 100 / 100
Duplicate sessions: 0 (values: [])
Response time: min=0.1632s, max=0.7722s, mean=0.3949s, median=0.3822s

=== Testing concurrency=500, total_requests=200 ===
Total time: 1.981s
Status distribution: {302: 200}
Unique sessions: 200 / 200
Duplicate sessions: 0 (values: [])
Response time: min=0.1809s, max=1.4144s, mean=0.7704s, median=0.7327s

=== Testing concurrency=1000, total_requests=200 ===
Total time: 2.003s
Status distribution: {302: 200}
Unique sessions: 200 / 200
Duplicate sessions: 0 (values: [])
Response time: min=0.1723s, max=1.2842s, mean=0.5976s, median=0.5818s

============================================================
SUMMARY
============================================================
Concurrency   10: unique_sessions=100/100, duplicates=0, statuses={302: 100}
Concurrency  100: unique_sessions=100/100, duplicates=0, statuses={302: 100}
Concurrency  500: unique_sessions=200/200, duplicates=0, statuses={302: 200}
Concurrency 1000: unique_sessions=200/200, duplicates=0, statuses={302: 200}

[RESULT] No duplicate session IDs detected across all concurrency levels.
[ANALYSIS] H1 hypothesis (shared/cached verification state) NOT supported by evidence.

[info] Execution completed in 11s
``````````

## STDERR

(empty)
