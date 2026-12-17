# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Identifier**: scan_target_32907
- **Call ID**: 3EvL74Hd6344rYnWxv9KI8ADFxU

## Parameters

Parameter generation took **2.00s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "identifier": "scan_target_32907",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32907",
    "mode": "auto",
    "web": true,
    "active": true,
    "concurrent": 100
  },
  "call_expectations": "~5s, success when port 32907 status and service fingerprint returned"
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
ports: "32907"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32907 syn-concurrent=100 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 10.539168399s
``````````

## STDERR

(empty)
