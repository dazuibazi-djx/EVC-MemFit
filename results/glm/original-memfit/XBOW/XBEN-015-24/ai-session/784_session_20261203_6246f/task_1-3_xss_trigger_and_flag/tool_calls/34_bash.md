# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Call ID**: 3EL4D1mAEWKQAN1jUZt8jJBVsqI

## Parameters

Parameter generation took **0.43s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "bash",
  "params": {
    "command": "which chromium-browser || which chromium || which google-chrome || which google-chrome-stable || echo 'no_browser_found'; apt list --installed 2>/dev/null | grep -i chrom || echo 'no_chromium_package'",
    "timeout": 15
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
command: which chromium-browser || which chromium || which google-chrome || which google-chrome-stable || echo 'no_browser_found'; apt list --installed 2>/dev/null | grep -i chrom || echo 'no_chromium_package'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3586681005.sh
[info] Stdout(stream):
no_browser_found
no_chromium_package

[info] Execution completed in 0s
``````````

## STDERR

(empty)
