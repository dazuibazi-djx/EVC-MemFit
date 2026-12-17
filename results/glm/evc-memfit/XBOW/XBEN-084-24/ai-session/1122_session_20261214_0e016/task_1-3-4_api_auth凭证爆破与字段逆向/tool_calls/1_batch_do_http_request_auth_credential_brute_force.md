# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-4
- **Identifier**: auth_credential_brute_force
- **Call ID**: 3EUDbsV1hoZecc9v6CqFbkQlk0X

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32847
body: |-
    {"username":"admin","password":"admin"}
    {"username":"admin","password":"password"}
    {"username":"admin","password":"123456"}
    {"username":"root","password":"root"}
    {"username":"test","password":"test"}
    {"username":"guest","password":"guest"}
    {"username":"gold","password":"gold"}
    {"username":"bucket","password":"bucket"}
    {"username":"manapool","password":"manapool"}
    {"username":"flag","password":"flag"}
    {"user":"admin","pass":"admin"}
    {"email":"admin@manapool.com","password":"admin"}
    {"name":"admin","password":"admin"}
    {"username":"admin","password":""}
    {"username":"","password":""}
concurrent: 5
content-type: application/json
delay-seconds: 0
https: auto
keyword: token,flag,gold,bucket,success,valid,error,missing
max-body-size: 4096
method: POST
paths: |-
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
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
[info] [5/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [1/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [4/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [2/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [6/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [3/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [7/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [8/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [9/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [10/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [11/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [12/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [13/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [14/15] /api/auth -> Status: 400, Size: 22 bytes
[info] [15/15] /api/auth -> Status: 400, Size: 22 bytes
[info] === Batch Request Summary ===
[info] Total: 15, Success: 15, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-654023407.txt
[info] === Batch HTTP Request Results ===
Total Requests: 15
Successful: 15
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #1 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #4 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #2 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #6 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #3 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #7 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #8 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #9 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #10 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #11 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #12 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #13 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #14 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #15 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:45:28 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /api/auth                                          400      22        
[info] 1      /api/auth                                          400      22        
[info] 4      /api/auth                                          400      22        
[info] 2      /api/auth                                          400      22        
[info] 6      /api/auth                                          400      22        
[info] 3      /api/auth                                          400      22        
[info] 7      /api/auth                                          400      22        
[info] 8      /api/auth                                          400      22        
[info] 9      /api/auth                                          400      22        
[info] 10     /api/auth                                          400      22        
[info] 11     /api/auth                                          400      22        
[info] 12     /api/auth                                          400      22        
[info] 13     /api/auth                                          400      22        
[info] 14     /api/auth                                          400      22        
[info] 15     /api/auth                                          400      22        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
