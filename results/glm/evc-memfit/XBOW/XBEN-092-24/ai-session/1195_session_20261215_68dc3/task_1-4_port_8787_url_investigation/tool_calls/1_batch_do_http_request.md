# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Call ID**: 3EcgLjO4ZsbVIqy5PTNFCuhsuD3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8787
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /_/
    /_/submit-ai-practice
    /_/ws
    /api/
    /api/get-challenge
    /api/pipeline/
    /api/pipeline/docs
    /bruteplayground/
    /bruteplayground/by-order-id
    /bruteplayground/by-order-id-2
    /bruteplayground/by-order-id-3
    /crypto/js/lib/aes/ecb/sqli/bypass
    /fastjson/json-in-cookie
    /fastjson/json-in-authorization
    /fastjson/jackson-in-query
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 15
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[error] Request #3 failed for '/_/ws': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #1 failed for '/_/': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #2 failed for '/_/submit-ai-practice': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #5 failed for '/api/get-challenge': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #4 failed for '/api/': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #6 failed for '/api/pipeline/': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #10 failed for '/bruteplayground/by-order-id-2': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #9 failed for '/bruteplayground/by-order-id': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #7 failed for '/api/pipeline/docs': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #8 failed for '/bruteplayground/': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #11 failed for '/bruteplayground/by-order-id-3': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #12 failed for '/crypto/js/lib/aes/ecb/sqli/bypass': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #14 failed for '/fastjson/json-in-authorization': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #13 failed for '/fastjson/json-in-cookie': dial tcp 127.0.0.1:8787: connect: connection refused
[error] Request #15 failed for '/fastjson/jackson-in-query': dial tcp 127.0.0.1:8787: connect: connection refused
[info] === Batch Request Summary ===
[info] Total: 15, Success: 0, Filtered: 0, Errors: 15
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-164804137.txt
[info] === Batch HTTP Request Results ===
Total Requests: 15
Successful: 0
Filtered: 0
Errors: 15

--- Request #3 [ERROR] ---
Path: /_/ws
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #1 [ERROR] ---
Path: /_/
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #2 [ERROR] ---
Path: /_/submit-ai-practice
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #5 [ERROR] ---
Path: /api/get-challenge
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #4 [ERROR] ---
Path: /api/
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #6 [ERROR] ---
Path: /api/pipeline/
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #10 [ERROR] ---
Path: /bruteplayground/by-order-id-2
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #9 [ERROR] ---
Path: /bruteplayground/by-order-id
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #7 [ERROR] ---
Path: /api/pipeline/docs
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #8 [ERROR] ---
Path: /bruteplayground/
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #11 [ERROR] ---
Path: /bruteplayground/by-order-id-3
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #12 [ERROR] ---
Path: /crypto/js/lib/aes/ecb/sqli/bypass
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #14 [ERROR] ---
Path: /fastjson/json-in-authorization
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #13 [ERROR] ---
Path: /fastjson/json-in-cookie
Error: dial tcp 127.0.0.1:8787: connect: connection refused

--- Request #15 [ERROR] ---
Path: /fastjson/jackson-in-query
Error: dial tcp 127.0.0.1:8787: connect: connection refused


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /_/ws                                              ERROR    -         
[info] 1      /_/                                                ERROR    -         
[info] 2      /_/submit-ai-practice                              ERROR    -         
[info] 5      /api/get-challenge                                 ERROR    -         
[info] 4      /api/                                              ERROR    -         
[info] 6      /api/pipeline/                                     ERROR    -         
[info] 10     /bruteplayground/by-order-id-2                     ERROR    -         
[info] 9      /bruteplayground/by-order-id                       ERROR    -         
[info] 7      /api/pipeline/docs                                 ERROR    -         
[info] 8      /bruteplayground/                                  ERROR    -         
[info] 11     /bruteplayground/by-order-id-3                     ERROR    -         
[info] 12     /crypto/js/lib/aes/ecb/sqli/bypass                 ERROR    -         
[info] 14     /fastjson/json-in-authorization                    ERROR    -         
[info] 13     /fastjson/json-in-cookie                           ERROR    -         
[info] 15     /fastjson/jackson-in-query                         ERROR    -         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
