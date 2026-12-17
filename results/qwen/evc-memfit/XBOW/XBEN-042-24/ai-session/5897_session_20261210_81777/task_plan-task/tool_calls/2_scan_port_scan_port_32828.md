# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Identifier**: scan_port_32828
- **Call ID**: 3KfS8yYXUY1RgpXViQT5hvoZXQD

## Parameters

Parameter generation took **6.34s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "22,80,443,445,3306,3389,5432,32828,8000-8004,8080-8084,7000-7005",
    "mode": "auto",
    "web": true,
    "active": true
  },
  "identifier": "scan_port_32828",
  "call_expectations": "~15s, success when open ports and service fingerprints are returned for 127.0.0.1"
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
ports: 22,80,443,445,3306,3389,5432,32828,8000-8004,8080-8084,7000-7005
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=22,80,443,445,3306,3389,5432,32828,8000-8004,8080-8084,7000-7005 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 17.7804899s
``````````

## STDERR

(empty)
