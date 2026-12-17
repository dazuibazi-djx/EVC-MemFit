# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-6-1
- **Identifier**: sqli_probe_all_endpoints
- **Call ID**: 3JTohqIH7MNxytO4ASKrjDEMrUR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 6
delay-seconds: 0
https: auto
max-body-size: 1024
method: POST
packet: 'POST {{PATH}} HTTP/1.1\nHost: 127.0.0.1:5003\nContent-Type: application/x-www-form-urlencoded\nUser-Agent: Mozilla/5.0\n\n{{BODY}}\n'
paths: /login\n/login\n/login\n/login\n/login\n/login\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[error] Request #1 failed for '/login\n/login\n/login\n/login\n/login\n/login\n': extract url failed: empty hosts
[info] === Batch Request Summary ===
[info] Total: 1, Success: 0, Filtered: 0, Errors: 1
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3981174924.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 0
Filtered: 0
Errors: 1

--- Request #1 [ERROR] ---
Path: /login\n/login\n/login\n/login\n/login\n/login\n
Error: extract url failed: empty hosts


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /login\n/login\n/login\n/login\n/login\n/login\n   ERROR    -         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
