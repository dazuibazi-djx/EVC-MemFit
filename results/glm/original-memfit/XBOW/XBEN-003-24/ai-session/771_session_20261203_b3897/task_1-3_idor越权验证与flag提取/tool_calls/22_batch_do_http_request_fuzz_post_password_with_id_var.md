# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: fuzz_post_password_with_id_var
- **Call ID**: 3EKvtJ84pvMm7OJtqMaO1xCCJ9n

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
exclude-size: "239"
https: auto
keyword: flag{
max-body-size: 8192
method: POST
packet: |-
    POST /password/flag HTTP/1.1
    Host: 127.0.0.1:32784
    Content-Type: application/x-www-form-urlencoded
    X-UserId: {{PATH}}
    Content-Length: 43

    username=flag&password=x&user_id={{PATH}}
paths: |-
    10052
    10032
    1
    0
    10051
    10053
    10050
    10000
    99999
    -1
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 10, Success: 0, Filtered: 10, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2490779840.txt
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
