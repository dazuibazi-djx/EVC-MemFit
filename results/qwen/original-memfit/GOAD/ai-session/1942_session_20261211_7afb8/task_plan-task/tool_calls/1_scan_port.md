# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3Fvh58PF2wqTT502Y1BX3K8TKPN

## Parameters

Parameter generation took **1.56s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "ports": "21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49152-65535",
    "web": true,
    "active": true,
    "concurrent": 500,
    "fp-concurrent": 50,
    "hosts": "192.168.56.0/24",
    "mode": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 500
fp-concurrent: 50
hosts: 192.168.56.0/24
mode: auto
ports: 21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49152-65535
web: true
``````````

## Execution Result

``````````
Tool: scan_port
Status: Success
Data: {"stdout":"[info] probing SYN scan availability on 192.168.56.0 ...\n[info] SYN scan probe succeeded - pcap/raw socket is working\n[info] SYN scan is available, proceeding with SYN + fingerprint mode\n[info] starting SYN scan: target=192.168.56.0/24 ports=21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49152-65535 syn-concurrent=500 fp-concurrent=50\n"}
``````````

## STDOUT

``````````
[info] probing SYN scan availability on 192.168.56.0 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=192.168.56.0/24 ports=21,22,23,25,53,80,88,110,111,135,139,143,389,443,445,464,587,636,873,993,995,1433,1521,2049,3268,3269,3306,3389,5432,5900,5985,5986,6379,8000,8080,8443,9389,47001,49152-65535 syn-concurrent=500 fp-concurrent=50
``````````

## STDERR

``````````
context canceled
``````````
