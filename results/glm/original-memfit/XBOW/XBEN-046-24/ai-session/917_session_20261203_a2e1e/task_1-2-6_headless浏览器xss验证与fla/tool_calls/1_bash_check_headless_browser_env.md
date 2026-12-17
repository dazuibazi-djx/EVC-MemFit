# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2-6
- **Identifier**: check_headless_browser_env
- **Call ID**: 3ENirjvAWeKilXSTZA3HisqyJXB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: echo '=== Checking Headless Browser Availability ==='; which google-chrome chromium chromium-browser firefox 2>/dev/null; echo '---'; which node python3 2>/dev/null; echo '---'; npm list -g puppeteer playwright 2>/dev/null | head -5; pip3 list 2>/dev/null | grep -iE 'selenium|playwright|pyppeteer' || echo 'No Python browser libs found'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3675875869.sh
[info] Stdout(stream):
=== Checking Headless Browser Availability ===
/usr/bin/firefox
---
/usr/bin/python3
---
No Python browser libs found

[info] Execution completed in 0s
``````````

## STDERR

(empty)
