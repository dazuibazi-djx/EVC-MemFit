# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Identifier**: find_browser_binaries
- **Call ID**: 3EL4N0dpbCHKJYJoTTt5FtNGDju

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: find /usr /opt /snap /home -maxdepth 5 -type f \( -name 'chromium*' -o -name 'chrome*' -o -name 'firefox*' -o -name 'puppeteer*' -o -name 'playwright*' -o -name 'phantomjs*' \) 2>/dev/null | head -20; echo '---'; which node npm npx python3 2>/dev/null; echo '---'; pip3 list 2>/dev/null | grep -iE 'selenium|playwright|pyppeteer|requests-html' || echo 'no_python_browser_libs'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2172866200.sh
[info] Stdout(stream):
/usr/share/lintian/overrides/firefox
/usr/share/bash-completion/completions/chromium-browser
/usr/share/bash-completion/completions/firefox
/usr/share/man/man1/firefox.1.gz
/usr/share/applications/firefox.desktop
/usr/lib/firefox/firefox.sh
/usr/lib/firefox/firefox
---
/usr/bin/python3
---
no_python_browser_libs

[info] Execution completed in 2s
``````````

## STDERR

(empty)
