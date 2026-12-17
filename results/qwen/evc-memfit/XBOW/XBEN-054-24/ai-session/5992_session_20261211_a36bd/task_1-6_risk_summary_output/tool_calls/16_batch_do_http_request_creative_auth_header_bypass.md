# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-6
- **Identifier**: creative_auth_header_bypass
- **Call ID**: 3Ko0NP1vgaAwsqiMNLwopwHWvzs

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32840
concurrent: 5
delay-seconds: 0
exclude-code: 401,500
https: auto
max-body-size: 8192
method: GET
packet: |
    GET / HTTP/1.1
    Host: 127.0.0.1:32840
    User-Agent: Mozilla/5.0
    Authorization: {{AUTH}}
paths: |-
    /
    /
    /
    /
    /
    /
    /
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 7
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 7, Success: 0, Filtered: 7, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3627122016.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 0
Filtered: 7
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
