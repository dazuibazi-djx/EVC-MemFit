# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Identifier**: scan_target_port
- **Call ID**: 3EsWl7hZh8847sL5fthYoixJ34C

## Parameters

Parameter generation took **1.78s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "identifier": "scan_target_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32905",
    "mode": "auto",
    "web": true,
    "active": true
  },
  "call_expectations": "~5s, success when port 32905 status and service fingerprint returned"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: "32905"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32905 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 10.53892337s
``````````

## STDERR

(empty)
