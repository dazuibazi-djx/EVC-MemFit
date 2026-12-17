# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KUR2ZV7e2RFCCpOMnzQQO7XRIi

## Parameters

Parameter generation took **15.33s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32788,80,443,8080,8000",
    "web": true,
    "mode": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: 32788,80,443,8080,8000
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32788,80,443,8080,8000 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 16.722877699s
``````````

## STDERR

(empty)
