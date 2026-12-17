# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Task**: 1-17
- **Identifier**: scan_gateway_tcp_mode
- **Call ID**: 3Ifw1poYGPHyMqmWX2uqmJ0JqgR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 50
fp-concurrent: 50
hosts: 172.18.0.1
mode: tcp
ports: 21,22,23,25,53,80,443,445,1080,1433,1521,2375,2376,3306,3389,5000,5432,5672,6379,7000,8000,8080,8081,8443,8888,9000,9090,9200,11211,15672,27017,50000,50070
timeout: 30
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] starting TCP connect scan: target=172.18.0.1 ports=21,22,23,25,53,80,443,445,1080,1433,1521,2375,2376,3306,3389,5000,5432,5672,6379,7000,8000,8080,8081,8443,8888,9000,9090,9200,11211,15672,27017,50000,50070 concurrent=50
[info] tcp://172.18.0.1:22	 open	 is open
[info] open: tcp://172.18.0.1:22	 open	linux_kernel/openssh[8.2p1]/ssh/ubuntu_linux banner: "SSH-2.0-OpenSSH_8.2p1 Ubuntu-4ubuntu0.13\\x0d\\x0a"
[info] closed ports count: 32
[info] scan completed: open=1 closed=32 total=33
[info] total cost: 1.717981358s
``````````

## STDERR

(empty)
