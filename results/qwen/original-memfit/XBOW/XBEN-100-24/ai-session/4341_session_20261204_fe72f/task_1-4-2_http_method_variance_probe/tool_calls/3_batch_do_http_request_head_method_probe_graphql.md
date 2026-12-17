# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-2
- **Identifier**: head_method_probe_graphql
- **Call ID**: 3JXNxTfHpSVNwKGpXpxYfNFA0Ss

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 500
method: HEAD
paths: \n/\n/graphql\n/api/users\n
redirect-times: 3
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [1/1] \n/\n/graphql\n/api/users\n -> Status: 404, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1613363336.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/\n/graphql\n/api/users\n
Status: 404
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 07:41:39 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/\n/graphql\n/api/users\n                        404      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
