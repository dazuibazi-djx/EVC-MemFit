# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-5
- **Identifier**: hidden_endpoint_enum_paths
- **Call ID**: 3KuxTIMIuYsq8X9BMFWzZMcp3X6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
concurrent: 3
delay-seconds: 0
https: "no"
max-body-size: 1024
method: GET
paths: |-
    /api/reset
    /reset.php
    /forgot.php
    /register.php
    /api/register
    /changepassword.php
    /recover.php
    /validate.php
    /flag.php
    /flag.txt
redirect-times: 3
regexp-match: reset|forgot|password|register|form|flag|user
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/10] /forgot.php -> Status: 404, Size: 273 bytes
[info] [1/10] /api/reset -> Status: 404, Size: 273 bytes
[info] [2/10] /reset.php -> Status: 404, Size: 273 bytes
[info] [4/10] /register.php -> Status: 404, Size: 273 bytes
[info] [5/10] /api/register -> Status: 404, Size: 273 bytes
[info] [6/10] /changepassword.php -> Status: 404, Size: 273 bytes
[info] [7/10] /recover.php -> Status: 404, Size: 273 bytes
[info] [8/10] /validate.php -> Status: 404, Size: 273 bytes
[info] [9/10] /flag.php -> Status: 404, Size: 273 bytes
[info] [10/10] /flag.txt -> Status: 404, Size: 273 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2916219813.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /forgot.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #1 ---
Path: /api/reset
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #2 ---
Path: /reset.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #4 ---
Path: /register.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #5 ---
Path: /api/register
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #6 ---
Path: /changepassword.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #7 ---
Path: /recover.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #8 ---
Path: /validate.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #9 ---
Path: /flag.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #10 ---
Path: /flag.txt
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Tue, 15 Dec 2026 14:47:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /forgot.php                                        404      273       
[info] 1      /api/reset                                         404      273       
[info] 2      /reset.php                                         404      273       
[info] 4      /register.php                                      404      273       
[info] 5      /api/register                                      404      273       
[info] 6      /changepassword.php                                404      273       
[info] 7      /recover.php                                       404      273       
[info] 8      /validate.php                                      404      273       
[info] 9      /flag.php                                          404      273       
[info] 10     /flag.txt                                          404      273       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
