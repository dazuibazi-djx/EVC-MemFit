# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: 1-1-2
- **Call ID**: 3ENOxlTWxmZEm7hQjUTsddOd3Ne

## Parameters

Parameter generation took **3.61s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "1-65535",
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
ports: 1-65535
web: true
``````````

## Execution Result

``````````
Tool: scan_port
Status: Success
Data: {"stdout":"[info] WARNING: full-range port scan requested (1-65535). this will create tens of thousands of fingerprint probes; consider lowering fp-concurrent or scanning a narrower range\n[info] probing SYN scan availability on 127.0.0.1 ...\n[info] SYN scan probe succeeded - pcap/raw socket is working\n[info] SYN scan is available, proceeding with SYN + fingerprint mode\n[info] starting SYN scan: target=127.0.0.1 ports=1-65535 syn-concurrent=2000 fp-concurrent=50\n"}
``````````

## STDOUT

``````````
[info] WARNING: full-range port scan requested (1-65535). this will create tens of thousands of fingerprint probes; consider lowering fp-concurrent or scanning a narrower range
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=1-65535 syn-concurrent=2000 fp-concurrent=50
``````````

## STDERR

``````````
context canceled
``````````
