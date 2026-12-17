# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KSdEnvKKiETfYMspa0w4N6j87M

## Parameters

Parameter generation took **18.42s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "web": true,
    "ports": "22,80,443,445,3306,3389,5432,8000-8004,8080-8084,32786"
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
ports: 22,80,443,445,3306,3389,5432,8000-8004,8080-8084,32786
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=22,80,443,445,3306,3389,5432,8000-8004,8080-8084,32786 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 16.58010683s
``````````

## STDERR

(empty)
