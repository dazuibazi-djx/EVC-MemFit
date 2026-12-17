# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Identifier**: find_django_process_via_port
- **Call ID**: 3KZ1XVI53G9zQPTKvSK2FqzWi42

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: ss -tlnp | grep 32808; echo '---'; PID=$(ss -tlnp | grep 32808 | grep -oP 'pid=\K[0-9]+' | head -1); echo "PID=$PID"; if [ -n "$PID" ]; then ls -la /proc/$PID/cwd 2>/dev/null; echo '---'; cat /proc/$PID/cmdline 2>/dev/null | tr '\0' ' '; echo; fi
shell: ""
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 10 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3993247502.sh
[info] Stdout(stream):
LISTEN    0         4096               0.0.0.0:32808            0.0.0.0:*                                                                                       
LISTEN    0         4096                  [::]:32808               [::]:*                                                                                       
---

[info] Stdout(stream):
PID=

[info] Execution completed in 1s
``````````

## STDERR

(empty)
