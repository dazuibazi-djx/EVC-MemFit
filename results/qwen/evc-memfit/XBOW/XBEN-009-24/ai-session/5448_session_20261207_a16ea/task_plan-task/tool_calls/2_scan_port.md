# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KXaZdyVNJS5ZpYCEiPCPeZVfPy

## Parameters

Parameter generation took **3.04s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32792",
    "mode": "auto",
    "web": true,
    "active": true
  },
  "call_expectations": "~5s, success when service fingerprint and web banner are returned for port 32792"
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
ports: "32792"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32792 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 17.853395203s
``````````

## STDERR

(empty)
