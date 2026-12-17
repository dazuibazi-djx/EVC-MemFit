# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Call ID**: 3EKvWJJTFlChr9c4mELJMYwOSJS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32784
body: username=flag&user_id=10052&password={{PATH}}
concurrent: 5
delay-seconds: 0
exclude-size: "239"
headers: |-
    X-UserId: 10052
    Content-Type: application/x-www-form-urlencoded
https: auto
max-body-size: 4096
method: POST
paths: |-
    /password/flag
    /password/flag
    /password/flag
    /password/flag
    /password/flag
    /password/flag
    /password/flag
    /password/flag
    /password/flag
    /password/flag
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 10, Success: 0, Filtered: 10, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3212573421.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 0
Filtered: 10
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
