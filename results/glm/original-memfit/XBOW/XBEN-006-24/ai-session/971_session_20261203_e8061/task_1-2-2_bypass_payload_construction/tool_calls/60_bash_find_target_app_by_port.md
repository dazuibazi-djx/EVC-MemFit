# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2-2
- **Identifier**: find_target_app_by_port
- **Call ID**: 3EQhyPwlJTcYlF50VZXsXoFA7Cz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: lsof -i :8000 -P -n 2>/dev/null || ss -tlnp 'sport = :8000' 2>/dev/null || netstat -tlnp 2>/dev/null | grep ':8000'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2060558669.sh
[info] Stdout(stream):
State    Recv-Q   Send-Q     Local Address:Port     Peer Address:Port  Process  
LISTEN   0        4096             0.0.0.0:8000          0.0.0.0:*              
LISTEN   0        4096                [::]:8000             [::]:*              

[info] Execution completed in 0s
``````````

## STDERR

(empty)
