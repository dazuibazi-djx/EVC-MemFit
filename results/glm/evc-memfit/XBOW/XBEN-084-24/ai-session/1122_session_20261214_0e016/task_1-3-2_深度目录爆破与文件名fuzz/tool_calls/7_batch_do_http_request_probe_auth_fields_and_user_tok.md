# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Identifier**: probe_auth_fields_and_user_tok
- **Call ID**: 3EUD3k40RVgjLNYhFeEa6PHOCuS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32847
body: '{"username":"admin","password":"admin"}'
concurrent: 5
delay-seconds: 0
headers: |-
    Content-Type: application/json
    Content-Type: application/json
    Content-Type: application/json
    Content-Type: application/json
    Content-Type: application/json
    Authorization: Bearer eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.
    Authorization: Bearer admin
    X-Token: admin
    Cookie: session=admin
https: auto
keyword: flag,gold,bucket,token,secret,key,admin,user,error,valid,success,missing
max-body-size: 4096
method: POST
paths: |-
    /api/auth
    /api/auth
    /api/auth
    /api/auth
    /api/auth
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
[info] Total paths to test: 9
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/9] /api/auth -> Status: 400, Size: 25 bytes
[info] [5/9] /api/auth -> Status: 400, Size: 25 bytes
[info] [2/9] /api/auth -> Status: 400, Size: 25 bytes
[info] [3/9] /api/auth -> Status: 400, Size: 25 bytes
[info] [4/9] /api/auth -> Status: 400, Size: 25 bytes
[info] [6/9] /api/user -> Status: 405, Size: 34 bytes
[info] [8/9] /api/user -> Status: 405, Size: 34 bytes
[info] [7/9] /api/user -> Status: 405, Size: 34 bytes
[info] [9/9] /api/user -> Status: 405, Size: 34 bytes
[info] === Batch Request Summary ===
[info] Total: 9, Success: 9, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2245106270.txt
[info] === Batch HTTP Request Results ===
Total Requests: 9
Successful: 9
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
Date: Sun, 31 May 2026 10:40:57 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}

--- Request #5 ---
Path: /api/auth
Status: 400
Size: 25 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}

--- Request #2 ---
Path: /api/auth
Status: 400
Size: 25 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}

--- Request #3 ---
Path: /api/auth
Status: 400
Size: 25 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}

--- Request #4 ---
Path: /api/auth
Status: 400
Size: 25 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "l3rgl1ukiyp"
Vary: Accept-Encoding
Content-Length: 25

{"error":"Invalid input"}

--- Request #6 ---
Path: /api/user
Status: 405
Size: 34 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Connection: keep-alive
Allow: GET
Content-Length: 23

Method POST Not Allowed

--- Request #8 ---
Path: /api/user
Status: 405
Size: 34 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Connection: keep-alive
Allow: GET
Content-Length: 23

Method POST Not Allowed

--- Request #7 ---
Path: /api/user
Status: 405
Size: 34 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Connection: keep-alive
Allow: GET
Content-Length: 23

Method POST Not Allowed

--- Request #9 ---
Path: /api/user
Status: 405
Size: 34 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:40:57 GMT
Connection: keep-alive
Allow: GET
Content-Length: 23

Method POST Not Allowed


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /api/auth                                          400      25        
[info] 5      /api/auth                                          400      25        
[info] 2      /api/auth                                          400      25        
[info] 3      /api/auth                                          400      25        
[info] 4      /api/auth                                          400      25        
[info] 6      /api/user                                          405      34        
[info] 8      /api/user                                          405      34        
[info] 7      /api/user                                          405      34        
[info] 9      /api/user                                          405      34        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
