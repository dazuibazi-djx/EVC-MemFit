# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-2
- **Identifier**: check_callback_capture
- **Call ID**: 3IiX0cNXqjhGYhpj8geQJzelVqT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: cat /tmp/callback_capture.txt 2>/dev/null; echo "---EXIT:$?---"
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3584799620.sh
[info] Stdout(stream):
nc: Address already in use
---EXIT:0---

[info] Execution completed in 0s
``````````

## STDERR

(empty)
