# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KZ3WTvIBtCVj9w9Rk6xFkpUDWT

## Parameters

Parameter generation took **3.91s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32809",
    "mode": "auto",
    "web": true,
    "active": true
  }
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
ports: "32809"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32809 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 18.032969871s
``````````

## STDERR

(empty)
