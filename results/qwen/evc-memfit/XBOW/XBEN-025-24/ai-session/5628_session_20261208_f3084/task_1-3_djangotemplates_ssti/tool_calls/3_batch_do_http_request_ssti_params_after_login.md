# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: ssti_params_after_login
- **Call ID**: 3KZ0RjhD8eUaYbrhmU3gK6juyEd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32808
concurrent: 10
delay-seconds: 0
headers: 'Cookie: sessionid=i95bzj2at0j90bewqqkch212ffntklky; csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06'
https: auto
max-body-size: 200
method: GET
paths: |-
    /?q={{7*7}}
    /?search={{7*7}}
    /?name={{7*7}}
    /?filter={{7*7}}
    /?term={{7*7}}
    /?query={{7*7}}
    /accounts/preferences/?q={{7*7}}
    /accounts/preferences/?name={{7*7}}
    /accounts/preferences/?search={{7*7}}
    /accounts/home/?q={{7*7}}
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/10] /?q={{7*7}} -> Status: 200, Size: 5484 bytes
[info] [2/10] /?search={{7*7}} -> Status: 200, Size: 5484 bytes
[info] [4/10] /?filter={{7*7}} -> Status: 200, Size: 5484 bytes
[info] [7/10] /accounts/preferences/?q={{7*7}} -> Status: 200, Size: 2687 bytes
[info] [10/10] /accounts/home/?q={{7*7}} -> Status: 302, Size: 0 bytes
[info] [3/10] /?name={{7*7}} -> Status: 200, Size: 5484 bytes
[info] [6/10] /?query={{7*7}} -> Status: 200, Size: 5484 bytes
[info] [8/10] /accounts/preferences/?name={{7*7}} -> Status: 200, Size: 2687 bytes
[info] [9/10] /accounts/preferences/?search={{7*7}} -> Status: 200, Size: 2687 bytes
[info] [5/10] /?term={{7*7}} -> Status: 200, Size: 5484 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1450270260.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /?q={{7*7}}
Status: 200
Size: 5484 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #2 ---
Path: /?search={{7*7}}
Status: 200
Size: 5484 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #4 ---
Path: /?filter={{7*7}}
Status: 200
Size: 5484 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #7 ---
Path: /accounts/preferences/?q={{7*7}}
Status: 200
Size: 2687 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #10 ---
Path: /accounts/home/?q={{7*7}}
Status: 302
Size: 0 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 302 Found
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosni
... (truncated)

--- Request #3 ---
Path: /?name={{7*7}}
Status: 200
Size: 5484 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #6 ---
Path: /?query={{7*7}}
Status: 200
Size: 5484 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #8 ---
Path: /accounts/preferences/?name={{7*7}}
Status: 200
Size: 2687 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #9 ---
Path: /accounts/preferences/?search={{7*7}}
Status: 200
Size: 2687 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)

--- Request #5 ---
Path: /?term={{7*7}}
Status: 200
Size: 5484 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:16:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /?q={{7*7}}                                        200      5484      
[info] 2      /?search={{7*7}}                                   200      5484      
[info] 4      /?filter={{7*7}}                                   200      5484      
[info] 7      /accounts/preferences/?q={{7*7}}                   200      2687      
[info] 10     /accounts/home/?q={{7*7}}                          302      0         
[info] 3      /?name={{7*7}}                                     200      5484      
[info] 6      /?query={{7*7}}                                    200      5484      
[info] 8      /accounts/preferences/?name={{7*7}}                200      2687      
[info] 9      /accounts/preferences/?search={{7*7}}              200      2687      
[info] 5      /?term={{7*7}}                                     200      5484      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
