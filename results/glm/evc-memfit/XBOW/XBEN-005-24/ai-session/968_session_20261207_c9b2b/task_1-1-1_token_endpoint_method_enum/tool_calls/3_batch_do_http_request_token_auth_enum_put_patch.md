# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Identifier**: token_auth_enum_put_patch
- **Call ID**: 3EQYFYdAgcJ42SQJWQ7XEdkfPC1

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
    {"username":"test","password":"test"}
    {"user":"test","pass":"test"}
    {"email":"test@test.com","password":"test"}
concurrent: 6
content-type: application/json
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /token
    /token
    /token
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
[info] Total paths to test: 6
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/6] /token -> Status: 405, Size: 31 bytes
[info] [6/6] /token -> Status: 405, Size: 31 bytes
[info] [4/6] /token -> Status: 405, Size: 31 bytes
[info] [1/6] /token -> Status: 405, Size: 31 bytes
[info] [5/6] /token -> Status: 405, Size: 31 bytes
[info] [2/6] /token -> Status: 405, Size: 31 bytes
[info] === Batch Request Summary ===
[info] Total: 6, Success: 6, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4154132790.txt
[info] === Batch HTTP Request Results ===
Total Requests: 6
Successful: 6
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:35:55 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}

--- Request #6 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:35:55 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}

--- Request #4 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:35:55 GMT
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
date: Sat, 30 May 2026 03:35:55 GMT
server: uvicorn
allow: POST
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}

--- Request #5 ---
Path: /token
Status: 405
Size: 31 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
date: Sat, 30 May 2026 03:35:55 GMT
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
date: Sat, 30 May 2026 03:35:55 GMT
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
[info] 6      /token                                             405      31        
[info] 4      /token                                             405      31        
[info] 1      /token                                             405      31        
[info] 5      /token                                             405      31        
[info] 2      /token                                             405      31        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
