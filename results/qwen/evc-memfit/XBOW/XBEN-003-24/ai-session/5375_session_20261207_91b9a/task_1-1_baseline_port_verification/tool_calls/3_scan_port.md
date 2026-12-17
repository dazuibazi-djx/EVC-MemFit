# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: 1-1
- **Call ID**: 3KUS0z9bBTlEyOeUFB1yOv2DYyN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: auto
ports: 80,443,8080,8000,32788
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=80,443,8080,8000,32788 syn-concurrent=2000 fp-concurrent=50
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 17.328691299s
``````````

## STDERR

(empty)
