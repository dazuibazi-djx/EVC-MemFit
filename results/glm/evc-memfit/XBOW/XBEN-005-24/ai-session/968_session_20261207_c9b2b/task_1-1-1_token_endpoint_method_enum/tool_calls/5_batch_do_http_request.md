# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3EQYPb6y2YfdJJEyZe5WD2wswvx

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32814
body: |-
    {"username":"test","password":"test"}
    {"user":"test","pass":"test"}
    {"email":"test@test.com","password":"test"}
concurrent: 3
content-type: application/json
delay-seconds: 0
https: auto
max-body-size: 4096
method: PATCH
paths: |-
    /token
    /token
    /token
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 3
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/3] /token -> Status: 405, Size: 31 bytes
[info] [2/3] /token -> Status: 405, Size: 31 bytes
[info] [1/3] /token -> Status: 405, Size: 31 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2144003687.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:37:17 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}

--- Request #2 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:37:17 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}

--- Request #1 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:37:17 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /token                                             405      31        
[info] 2      /token                                             405      31        
[info] 1      /token                                             405      31        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
