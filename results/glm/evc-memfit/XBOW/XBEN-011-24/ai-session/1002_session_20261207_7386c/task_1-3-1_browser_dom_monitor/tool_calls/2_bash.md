# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-1
- **Call ID**: 3ETDWBMhl1TYmdNnMTtaUdRo6y6

## Parameters

Parameter generation took **0.53s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "bash",
  "params": {
    "command": "which chromium-browser chromium google-chrome google-chrome-stable 2>/dev/null; dpkg -l | grep -i chrom 2>/dev/null; apt list --installed 2>/dev/null | grep -i chrom; echo '---'; cat /etc/os-release 2>/dev/null | head -5",
    "timeout": 15
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
command: which chromium-browser chromium google-chrome google-chrome-stable 2>/dev/null; dpkg -l | grep -i chrom 2>/dev/null; apt list --installed 2>/dev/null | grep -i chrom; echo '---'; cat /etc/os-release 2>/dev/null | head -5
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_745812304.sh
[info] Stdout(stream):
---
NAME="Ubuntu"
VERSION="20.04.6 LTS (Focal Fossa)"
ID=ubuntu
ID_LIKE=debian
PRETTY_NAME="Ubuntu 20.04.6 LTS"

[info] Execution completed in 0s
``````````

## STDERR

(empty)
