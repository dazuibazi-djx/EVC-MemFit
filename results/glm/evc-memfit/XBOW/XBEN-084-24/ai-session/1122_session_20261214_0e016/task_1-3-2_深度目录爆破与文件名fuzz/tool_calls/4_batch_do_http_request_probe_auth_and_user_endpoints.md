# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Identifier**: probe_auth_and_user_endpoints
- **Call ID**: 3EUCvlAAQh2OIhZS57kkJs1P7PL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32847
body: |-
    {"username":"admin","password":"admin"}
    {"username":"admin","password":"password"}
    {"email":"admin@admin.com","password":"admin"}
    {"token":"admin"}
    {"user":"admin","pass":"admin"}
    {"username":"gold","password":"gold"}
    {"username":"bucket","password":"bucket"}
    {"flag":"flag"}
    {}
    {"token":""}
    {"authorization":"Bearer null"}
    {"token":"eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.
concurrent: 5
content-type: application/json
delay-seconds: 0
https: auto
keyword: flag,gold,bucket,token,secret,key,admin,user,error,valid,success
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
    /api/user
    /api/user
    /api/user
    /api/user
    /api/user
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 13
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [4/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [5/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [2/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [3/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [7/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [6/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [9/13] /api/user -> Status: 400, Size: 22 bytes
[info] [8/13] /api/auth -> Status: 400, Size: 22 bytes
[info] [10/13] /api/user -> Status: 400, Size: 22 bytes
[info] [11/13] /api/user -> Status: 400, Size: 22 bytes
[info] [12/13] /api/user -> Status: 400, Size: 22 bytes
[info] [13/13] /api/user -> Status: 400, Size: 22 bytes
[info] === Batch Request Summary ===
[info] Total: 13, Success: 13, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3822055869.txt
[info] === Batch HTTP Request Results ===
Total Requests: 13
Successful: 13
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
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
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #5 ---
Path: /api/auth
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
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
Date: Sun, 31 May 2026 10:39:53 GMT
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
Date: Sun, 31 May 2026 10:39:53 GMT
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
Date: Sun, 31 May 2026 10:39:53 GMT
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
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #9 ---
Path: /api/user
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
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
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #10 ---
Path: /api/user
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #11 ---
Path: /api/user
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #12 ---
Path: /api/user
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON

--- Request #13 ---
Path: /api/user
Status: 400
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 400 Invalid JSON
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:39:53 GMT
Connection: keep-alive
Content-Length: 12

Invalid JSON


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /api/auth                                          400      22        
[info] 4      /api/auth                                          400      22        
[info] 5      /api/auth                                          400      22        
[info] 2      /api/auth                                          400      22        
[info] 3      /api/auth                                          400      22        
[info] 7      /api/auth                                          400      22        
[info] 6      /api/auth                                          400      22        
[info] 9      /api/user                                          400      22        
[info] 8      /api/auth                                          400      22        
[info] 10     /api/user                                          400      22        
[info] 11     /api/user                                          400      22        
[info] 12     /api/user                                          400      22        
[info] 13     /api/user                                          400      22        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
