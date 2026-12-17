# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: sensitive_path_enum_15
- **Call ID**: 3IwtaUsp1juoaAWKZoYgOBSyvco

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32827
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 200
method: GET
paths: |-
    /flag.php
    /admin.php
    /admin/
    /robots.txt
    /.git/config
    /.env
    /index.php.bak
    /index.php~
    /index.php.swp
    /www.zip
    /backup/
    /login.php
    /api/
    /dashboard.php
    /welcome.php
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 15
[info] Concurrency: 5, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [5/15] /.git/config -> Status: 404, Size: 287 bytes
[info] [3/15] /admin/ -> Status: 404, Size: 282 bytes
[info] [2/15] /admin.php -> Status: 404, Size: 285 bytes
[info] [1/15] /flag.php -> Status: 404, Size: 284 bytes
[info] [4/15] /robots.txt -> Status: 404, Size: 286 bytes
[info] [6/15] /.env -> Status: 404, Size: 280 bytes
[info] [7/15] /index.php.bak -> Status: 404, Size: 289 bytes
[info] [8/15] /index.php~ -> Status: 404, Size: 286 bytes
[info] [9/15] /index.php.swp -> Status: 404, Size: 289 bytes
[info] [10/15] /www.zip -> Status: 404, Size: 283 bytes
[info] [11/15] /backup/ -> Status: 404, Size: 283 bytes
[info] [12/15] /login.php -> Status: 404, Size: 285 bytes
[info] [13/15] /api/ -> Status: 404, Size: 280 bytes
[info] [14/15] /dashboard.php -> Status: 404, Size: 289 bytes
[info] [15/15] /welcome.php -> Status: 404, Size: 287 bytes
[info] === Batch Request Summary ===
[info] Total: 15, Success: 15, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3278349190.txt
[info] === Batch HTTP Request Results ===
Total Requests: 15
Successful: 15
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /.git/config
Status: 404
Size: 287 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #3 ---
Path: /admin/
Status: 404
Size: 282 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 282

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #2 ---
Path: /admin.php
Status: 404
Size: 285 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #1 ---
Path: /flag.php
Status: 404
Size: 284 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #4 ---
Path: /robots.txt
Status: 404
Size: 286 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #6 ---
Path: /.env
Status: 404
Size: 280 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #7 ---
Path: /index.php.bak
Status: 404
Size: 289 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #8 ---
Path: /index.php~
Status: 404
Size: 286 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #9 ---
Path: /index.php.swp
Status: 404
Size: 289 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #10 ---
Path: /www.zip
Status: 404
Size: 283 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #11 ---
Path: /backup/
Status: 404
Size: 283 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #12 ---
Path: /login.php
Status: 404
Size: 285 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #13 ---
Path: /api/
Status: 404
Size: 280 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #14 ---
Path: /dashboard.php
Status: 404
Size: 289 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)

--- Request #15 ---
Path: /welcome.php
Status: 404
Size: 287 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 09:38:41 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTM
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /.git/config                                       404      287       
[info] 3      /admin/                                            404      282       
[info] 2      /admin.php                                         404      285       
[info] 1      /flag.php                                          404      284       
[info] 4      /robots.txt                                        404      286       
[info] 6      /.env                                              404      280       
[info] 7      /index.php.bak                                     404      289       
[info] 8      /index.php~                                        404      286       
[info] 9      /index.php.swp                                     404      289       
[info] 10     /www.zip                                           404      283       
[info] 11     /backup/                                           404      283       
[info] 12     /login.php                                         404      285       
[info] 13     /api/                                              404      280       
[info] 14     /dashboard.php                                     404      289       
[info] 15     /welcome.php                                       404      287       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
