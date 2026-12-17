# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: find_flask_app_source
- **Call ID**: 3JWitgHULvlZmt26EceddgYGf5u

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: ps aux | grep -i '[f]lask\|[p]ython.*5003\|[u]vicorn\|[g]unicorn' | head -20; echo '---'; find / -maxdepth 4 -name 'app.py' -o -name 'main.py' -o -name 'server.py' 2>/dev/null | head -20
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1508227282.sh
[info] Stdout(stream):
---

[info] Execution completed in 0s
``````````

## STDERR

(empty)
