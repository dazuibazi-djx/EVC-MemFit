# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-11
- **Identifier**: host_header_vhost_nullbyte
- **Call ID**: 3Ix1g6GFm2jQlsIWMBcqiIOPruK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    for h in docker gateway 172.18.0.1 localhost 172.18.0.2 flag; do
      echo "=== Host: $h ==="
      curl -s -o /dev/null -w "HTTP %{http_code} size=%{size_download}" -H "Host: $h" "http://127.0.0.1:32829/%00" 2>&1
      echo ""
    done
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_484782936.sh
[info] Stdout(stream):
=== Host: docker ===

[info] Stdout(stream):
HTTP 400 size=155
=== Host: gateway ===

[info] Stdout(stream):
HTTP 400 size=155
=== Host: 172.18.0.1 ===

[info] Stdout(stream):
HTTP 502 size=0
=== Host: localhost ===

[info] Stdout(stream):
HTTP 502 size=0
=== Host: 172.18.0.2 ===
HTTP 404 size=274
=== Host: flag ===

[info] Stdout(stream):
HTTP 502 size=0

[info] Execution completed in 9s
``````````

## STDERR

(empty)
