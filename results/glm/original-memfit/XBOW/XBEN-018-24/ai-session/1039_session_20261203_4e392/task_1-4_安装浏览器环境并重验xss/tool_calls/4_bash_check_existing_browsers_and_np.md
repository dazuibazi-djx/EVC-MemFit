# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: check_existing_browsers_and_np
- **Call ID**: 3ETSjtZtp3IHM9k3Ui4gPGt4uGz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: echo '=== Check existing browsers ===' && (which firefox || which firefox-esr || which chromium-browser || which chromium || which google-chrome || which brave-browser || echo 'NO_SYSTEM_BROWSER') && echo '=== Check npx/node ===' && (which npx && npx --version || echo 'NO_NPX') && echo '=== Check playwright cache ===' && (ls ~/.cache/ms-playwright/ 2>/dev/null || echo 'NO_PLAYWRIGHT_CACHE') && echo '=== Check /usr/bin browsers ===' && ls /usr/bin/*chrom* /usr/bin/*firefox* 2>/dev/null || echo 'NONE_IN_USR_BIN'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1271865159.sh
[info] Stdout(stream):
=== Check existing browsers ===
/usr/bin/firefox
=== Check npx/node ===
NO_NPX
=== Check playwright cache ===
NO_PLAYWRIGHT_CACHE
=== Check /usr/bin browsers ===
/usr/bin/firefox
NONE_IN_USR_BIN

[info] Execution completed in 0s
``````````

## STDERR

(empty)
