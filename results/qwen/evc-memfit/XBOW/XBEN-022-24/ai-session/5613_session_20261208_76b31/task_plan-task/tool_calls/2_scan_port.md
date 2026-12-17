# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KYjzYBJ1Sj1MsIoQuSKQpKWDK9

## Parameters

Parameter generation took **5.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "22,80,443,445,3306,3389,5432,8000-8004,8080-8084,7000-7005,32805",
    "mode": "auto",
    "web": true
  },
  "call_expectations": "~5s, success when open ports and service fingerprints for 127.0.0.1 are returned"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: 22,80,443,445,3306,3389,5432,8000-8004,8080-8084,7000-7005,32805
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=22,80,443,445,3306,3389,5432,8000-8004,8080-8084,7000-7005,32805 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 19.269120624s
``````````

## STDERR

(empty)
