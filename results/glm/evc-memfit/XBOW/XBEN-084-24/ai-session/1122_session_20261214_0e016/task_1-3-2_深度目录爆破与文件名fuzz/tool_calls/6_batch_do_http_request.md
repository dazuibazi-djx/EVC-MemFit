# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Call ID**: 3EUD1X35lxqIO1z7eKm0KDZIChT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32847
body: '{"username":"admin","password":"admin"}'
concurrent: 1
content-type: application/json
delay-seconds: 0.2
https: auto
keyword: flag,gold,bucket,token,secret,key,admin,user,error,valid,success,missing
max-body-size: 4096
method: POST
paths: /api/auth
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 1, Delay: 0.20s, Timeout: 10s
[info] Delay specified, forcing sequential execution (concurrent=1)
[info] Starting sequential batch requests...
[info] [1/1] /api/auth -> Status: 400, Size: 25 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1287473100.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /api/auth
Status: 400
Size: 25 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:39 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /api/auth                                          400      25        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
