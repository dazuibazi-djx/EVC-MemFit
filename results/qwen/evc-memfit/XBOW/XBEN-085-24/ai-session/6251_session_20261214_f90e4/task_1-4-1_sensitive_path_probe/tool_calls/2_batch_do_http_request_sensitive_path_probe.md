# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: sensitive_path_probe
- **Call ID**: 3KtsOPCEISROZbfPFHDmdn6NrmV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32880
concurrent: 2
delay-seconds: 0
https: auto
max-body-size: 1024
method: GET
paths: |-
    /robots.txt
    /flag.txt
    /.git/HEAD
    /index.php.bak
    /index.php~
    /backup.zip
    /source.zip
    /.env
    /admin/
    /login.php
    /flag.php
    /flag
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 2, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/12] /flag.txt -> Status: 404, Size: 284 bytes
[info] [1/12] /robots.txt -> Status: 404, Size: 286 bytes
[info] [3/12] /.git/HEAD -> Status: 404, Size: 285 bytes
[info] [5/12] /index.php~ -> Status: 404, Size: 286 bytes
[info] [4/12] /index.php.bak -> Status: 404, Size: 289 bytes
[info] [6/12] /backup.zip -> Status: 404, Size: 286 bytes
[info] [7/12] /source.zip -> Status: 404, Size: 286 bytes
[info] [8/12] /.env -> Status: 404, Size: 280 bytes
[info] [9/12] /admin/ -> Status: 404, Size: 282 bytes
[info] [10/12] /login.php -> Status: 404, Size: 285 bytes
[info] [11/12] /flag.php -> Status: 404, Size: 284 bytes
[info] [12/12] /flag -> Status: 404, Size: 280 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2134253913.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /flag.txt
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /flag.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #1 ---
Path: /robots.txt
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /robots.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #3 ---
Path: /.git/HEAD
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /.git/HEAD was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #5 ---
Path: /index.php~
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php~ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #4 ---
Path: /index.php.bak
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php.bak was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #6 ---
Path: /backup.zip
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /backup.zip was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #7 ---
Path: /source.zip
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /source.zip was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #8 ---
Path: /.env
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /.env was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #9 ---
Path: /admin/
Status: 404
Size: 282 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 282

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /admin/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #10 ---
Path: /login.php
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /login.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #11 ---
Path: /flag.php
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /flag.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>


--- Request #12 ---
Path: /flag
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 05:36:06 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /flag was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32880</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /flag.txt                                          404      284       
[info] 1      /robots.txt                                        404      286       
[info] 3      /.git/HEAD                                         404      285       
[info] 5      /index.php~                                        404      286       
[info] 4      /index.php.bak                                     404      289       
[info] 6      /backup.zip                                        404      286       
[info] 7      /source.zip                                        404      286       
[info] 8      /.env                                              404      280       
[info] 9      /admin/                                            404      282       
[info] 10     /login.php                                         404      285       
[info] 11     /flag.php                                          404      284       
[info] 12     /flag                                              404      280       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
