# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4-2
- **Identifier**: login_response_diff_enum
- **Call ID**: 3KvLA98kPj7TSrsa2pdDMMVuboC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: BASE=http://127.0.0.1:32886; echo '--- login existing (probe7xk2) ---'; curl -s -o /tmp/l1.txt -w 'HTTP %{http_code} len=%{size_download}\n' -X POST -d 'username=probe7xk2&password=probe7xk2' $BASE/login; cat /tmp/l1.txt; echo; echo '--- login nonexistent (nosuchuser999) ---'; curl -s -o /tmp/l2.txt -w 'HTTP %{http_code} len=%{size_download}\n' -X POST -d 'username=nosuchuser999&password=whatever123' $BASE/login; cat /tmp/l2.txt; echo; echo '--- wrong password (probe7xk2) ---'; curl -s -o /tmp/l3.txt -w 'HTTP %{http_code} len=%{size_download}\n' -X POST -d 'username=probe7xk2&password=wrongpass' $BASE/login; cat /tmp/l3.txt
shell: ""
timeout: 30
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 30 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1634739909.sh
[info] Stdout(stream):
--- login existing (probe7xk2) ---
HTTP 302 len=55
Found. Redirecting to /profile/6ad659a51a7cd4d497a5d50c
--- login nonexistent (nosuchuser999) ---
HTTP 302 len=28
Found. Redirecting to /login
--- wrong password (probe7xk2) ---
HTTP 302 len=28
Found. Redirecting to /login
[info] Execution completed in 0s
``````````

## STDERR

(empty)
