# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KYhJf0YZBADW4hlKLvlXjoFyWs

## Parameters

Parameter generation took **7.03s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "22,80,443,445,1337,3306,3389,5432,6379,8000-8010,8080-8090,8443,9000-9200,27017,32803",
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
ports: 22,80,443,445,1337,3306,3389,5432,6379,8000-8010,8080-8090,8443,9000-9200,27017,32803
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=22,80,443,445,1337,3306,3389,5432,6379,8000-8010,8080-8090,8443,9000-9200,27017,32803 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 18.984016967s
``````````

## STDERR

(empty)
