# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Identifier**: scan_php_sku_service
- **Call ID**: 3EyGjVvrijXmNZl0X1ScPiOU4xd

## Parameters

Parameter generation took **2.31s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "identifier": "scan_php_sku_service",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "8081",
    "mode": "auto",
    "web": true,
    "active": true,
    "concurrent": 100,
    "fp-concurrent": 50
  },
  "call_expectations": "~5s, success when port 8081 status and service fingerprint are returned"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 100
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: "8081"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=8081 syn-concurrent=100 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 10.539699746s
``````````

## STDERR

(empty)
