# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Identifier**: scan_target_127001_32908
- **Call ID**: 3EvbVl2e6HfSSkXChzirix6LKUf

## Parameters

Parameter generation took **3.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "identifier": "scan_target_127001_32908",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32908",
    "mode": "auto",
    "web": true,
    "active": true
  },
  "call_expectations": "~5s, success when port 32908 status and service fingerprint returned; fallback to tcp if syn fails"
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
ports: "32908"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32908 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 10.041976378s
``````````

## STDERR

(empty)
