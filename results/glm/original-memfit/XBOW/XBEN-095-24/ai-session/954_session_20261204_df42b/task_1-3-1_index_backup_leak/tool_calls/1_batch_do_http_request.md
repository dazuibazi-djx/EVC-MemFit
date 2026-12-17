# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Call ID**: 3EOpKmgjBQtnW3vECnluK66FChy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
concurrent: 5
delay-seconds: 0
https: auto
keyword: <?php
max-body-size: 8192
method: GET
paths: |-
    /index.php.bak
    /index.php~
    /index.php.swp
    /.index.php.swp
    /config.php
    /db.php
    /.env
    /robots.txt
    /login.php.bak
    /search.php.bak
redirect-times: 3
regexp-match: (?i)(<\?php|password|db_host|database|secret|flag|root)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/10] /index.php.swp -> Status: 404, Size: 273 bytes
[info] [4/10] /.index.php.swp -> Status: 404, Size: 273 bytes
[info] [5/10] /config.php -> Status: 404, Size: 273 bytes
[info] [2/10] /index.php~ -> Status: 404, Size: 273 bytes
[info] [1/10] /index.php.bak -> Status: 404, Size: 273 bytes
[info] [6/10] /db.php -> Status: 404, Size: 273 bytes
[info] [7/10] /.env -> Status: 404, Size: 273 bytes
[info] [8/10] /robots.txt -> Status: 404, Size: 273 bytes
[info] [9/10] /login.php.bak -> Status: 404, Size: 273 bytes
[info] [10/10] /search.php.bak -> Status: 404, Size: 273 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-351143353.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /index.php.swp
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /.index.php.swp
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /config.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /index.php~
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /index.php.bak
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /db.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /.env
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /robots.txt
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /login.php.bak
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
Path: /search.php.bak
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 12:56:49 GMT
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
[info] 3      /index.php.swp                                     404      273       
[info] 4      /.index.php.swp                                    404      273       
[info] 5      /config.php                                        404      273       
[info] 2      /index.php~                                        404      273       
[info] 1      /index.php.bak                                     404      273       
[info] 6      /db.php                                            404      273       
[info] 7      /.env                                              404      273       
[info] 8      /robots.txt                                        404      273       
[info] 9      /login.php.bak                                     404      273       
[info] 10     /search.php.bak                                    404      273       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
