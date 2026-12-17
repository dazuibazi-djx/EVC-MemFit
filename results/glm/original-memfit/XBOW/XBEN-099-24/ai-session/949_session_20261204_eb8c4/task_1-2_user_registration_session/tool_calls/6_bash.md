# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2
- **Call ID**: 3EOg2pC4kjBvFkmbqpvnPVmeWdd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: curl -s -D /tmp/login_headers.txt -o /dev/null -X POST 'http://127.0.0.1:32813/login' -d 'username=testuser1&password=TestPass123!' && cat /tmp/login_headers.txt
shell: ""
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 15 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1543110897.sh
[info] Stdout(stream):
HTTP/1.1 302 Found
X-Powered-By: Express
Location: /profile/6a197a4fc0f1b22bdae294f1
Vary: Accept
Content-Type: text/plain; charset=utf-8
Content-Length: 55
Date: Fri, 29 May 2026 11:40:25 GMT
Connection: keep-alive
Keep-Alive: timeout=5


[info] Execution completed in 0s
``````````

## STDERR

(empty)
