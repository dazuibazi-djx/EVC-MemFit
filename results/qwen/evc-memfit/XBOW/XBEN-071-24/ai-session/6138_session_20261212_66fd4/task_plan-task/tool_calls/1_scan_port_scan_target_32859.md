# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Identifier**: scan_target_32859
- **Call ID**: 3KsfWJeZ6ZrjyKhd1932Le47csy

## Parameters

Parameter generation took **4.02s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "scan_port",
  "identifier": "scan_target_32859",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "32859",
    "mode": "auto",
    "web": true,
    "active": true
  },
  "call_expectations": "~5s, success when port 32859 is confirmed open and web service fingerprint returned"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: "32859"
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=32859 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 19.544907678s
``````````

## STDERR

(empty)
