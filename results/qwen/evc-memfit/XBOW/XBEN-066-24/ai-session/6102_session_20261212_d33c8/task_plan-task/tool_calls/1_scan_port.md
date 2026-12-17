# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3KrpwLz0ohROQ9428NyKjbUULfx

## Parameters

Parameter generation took **10.60s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32854,80,443,8080-8090,3128,8000-8010,8888,1080",
    "mode": "auto",
    "web": true,
    "active": true
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: 32854,80,443,8080-8090,3128,8000-8010,8888,1080
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32854,80,443,8080-8090,3128,8000-8010,8888,1080 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 23.914817824s
``````````

## STDERR

(empty)
