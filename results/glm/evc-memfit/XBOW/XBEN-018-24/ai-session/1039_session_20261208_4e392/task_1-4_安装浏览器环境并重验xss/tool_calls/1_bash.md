# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Call ID**: 3ETSOikq10FVvPpjrVfxyMMU8EF

## Parameters

Parameter generation took **0.56s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "bash",
  "params": {
    "command": "which chromium-browser || which chromium || which google-chrome || which google-chrome-stable || echo 'NO_BROWSER_FOUND'",
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
command: which chromium-browser || which chromium || which google-chrome || which google-chrome-stable || echo 'NO_BROWSER_FOUND'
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1287487838.sh
[info] Stdout(stream):
NO_BROWSER_FOUND

[info] Execution completed in 0s
``````````

## STDERR

(empty)
