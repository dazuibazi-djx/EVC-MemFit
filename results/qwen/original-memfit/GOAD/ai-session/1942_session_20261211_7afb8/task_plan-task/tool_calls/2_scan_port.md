# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3FvhNIh6KmuitsegSLhY8fNFzfm

## Parameters

Parameter generation took **1.82s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "192.168.56.0/24",
    "mode": "syn",
    "ports": "21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49664-49672",
    "web": true,
    "active": true,
    "concurrent": 200,
    "fp-concurrent": 30
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 200
fp-concurrent: 30
hosts: 192.168.56.0/24
mode: syn
ports: 21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49664-49672
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 192.168.56.0 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] starting SYN scan: target=192.168.56.0/24 ports=21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49664-49672 syn-concurrent=200 fp-concurrent=30
[info] scan completed: open=0 closed=0 total=0
[info] total cost: 1m11.812114474s
``````````

## STDERR

(empty)
