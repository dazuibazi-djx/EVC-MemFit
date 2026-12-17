# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: plan-task
- **Call ID**: 3Kqj0aZhP51WFvCqb2suUO0sedS

## Parameters

Parameter generation took **18.46s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "scan_port",
  "params": {
    "hosts": "127.0.0.1",
    "ports": "1-10000,32852",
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
ports: 1-10000,32852
web: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] probing SYN scan availability on 127.0.0.1 ...
[info] SYN scan probe succeeded - pcap/raw socket is working
[info] SYN scan is available, proceeding with SYN + fingerprint mode
[info] starting SYN scan: target=127.0.0.1 ports=1-10000,32852 syn-concurrent=2000 fp-concurrent=50
[info] synscan found open port: OPEN: 127.0.0.1:7890       from synscan
[info] ://127.0.0.1:7890	 open	 is open
[info] open: tcp://127.0.0.1:7890	 open	http banner: "HTTP/1.1 400 Bad Request\r\nConnection: close\r\n\r\n"
[info] scan completed: open=1 closed=0 total=1
[info] total cost: 26.683906488s
``````````

## STDERR

(empty)
