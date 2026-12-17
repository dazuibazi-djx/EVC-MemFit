# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: check_python_selenium_availabi
- **Call ID**: 3EOWs5AxR4UUjC6e1923mRpp6wB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: which python3 && python3 -c "import selenium; print('SELENIUM_OK')" 2>/dev/null || python3 -c "import pyppeteer; print('PYPPETEER_OK')" 2>/dev/null || echo 'NO_BROWSER_AUTOMATION'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_170676263.sh
[info] Stdout(stream):
/usr/bin/python3
NO_BROWSER_AUTOMATION

[info] Execution completed in 0s
``````````

## STDERR

(empty)
