# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-4
- **Identifier**: s3_http_method_head_probe_2
- **Call ID**: 3JOPDRrbQd9iSkURXwElzbJ5VKj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32772
concurrent: 2
delay-seconds: 0
https: auto
max-body-size: 1024
method: HEAD
paths: |-
    /api/s3/
    /api/s3/gold
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 2, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/2] /api/s3/ -> Status: 308, Size: 0 bytes
[info] [2/2] /api/s3/gold -> Status: 404, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3531206667.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /api/s3/
Status: 308
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 308 Permanent Redirect
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 03:23:41 GMT
Connection: keep-alive
location: /api/s3
Refresh: 0;url=/api/s3



--- Request #2 ---
Path: /api/s3/gold
Status: 404
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 03:23:41 GMT
Connection: keep-alive
ETag: "12vp7unik91e"
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /api/s3/                                           308      0         
[info] 2      /api/s3/gold                                       404      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
