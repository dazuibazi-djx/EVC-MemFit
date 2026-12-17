# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Identifier**: token_auth_enum_post
- **Call ID**: 3EQYBo9bNdE1D4Y7WW2eie58DkA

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
method: POST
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
[info] [3/3] /token -> Status: 422, Size: 174 bytes
[info] [1/3] /token -> Status: 422, Size: 174 bytes
[info] [2/3] /token -> Status: 422, Size: 174 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1234497741.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /token
Status: 422
Size: 174 bytes
HTTPS: false
Response:
HTTP/1.1 422 Unprocessable Entity
date: Sat, 30 May 2026 03:35:27 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}

--- Request #1 ---
Path: /token
Status: 422
Size: 174 bytes
HTTPS: false
Response:
HTTP/1.1 422 Unprocessable Entity
date: Sat, 30 May 2026 03:35:27 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}

--- Request #2 ---
Path: /token
Status: 422
Size: 174 bytes
HTTPS: false
Response:
HTTP/1.1 422 Unprocessable Entity
date: Sat, 30 May 2026 03:35:27 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /token                                             422      174       
[info] 1      /token                                             422      174       
[info] 2      /token                                             422      174       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
