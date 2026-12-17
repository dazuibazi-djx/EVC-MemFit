# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: php_sensitive_file_probe
- **Call ID**: 3Ix5dgq1PbqmYX9SGGuYJKldTrS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32830
concurrent: 7
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /phpinfo.php
    /config.php
    /flag.php
    /admin.php
    /test.php
    /source.php
    /login.php
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 7
[info] Concurrency: 7, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/7] /phpinfo.php -> Status: 404, Size: 287 bytes
[info] [2/7] /config.php -> Status: 404, Size: 286 bytes
[info] [4/7] /admin.php -> Status: 404, Size: 285 bytes
[info] [5/7] /test.php -> Status: 404, Size: 284 bytes
[info] [7/7] /login.php -> Status: 404, Size: 285 bytes
[info] [6/7] /source.php -> Status: 404, Size: 286 bytes
[info] [3/7] /flag.php -> Status: 404, Size: 284 bytes
[info] === Batch Request Summary ===
[info] Total: 7, Success: 7, Filtered: 0, Errors: 0
[info] Request #3: Found keyword 'flag' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1079675761.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 7
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /phpinfo.php
Status: 404
Size: 287 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /phpinfo.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


--- Request #2 ---
Path: /config.php
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /config.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


--- Request #4 ---
Path: /admin.php
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /admin.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


--- Request #5 ---
Path: /test.php
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /test.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


--- Request #7 ---
Path: /login.php
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


--- Request #6 ---
Path: /source.php
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /source.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


--- Request #3 ---
Path: /flag.php
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 11:17:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
</body></html>


Keyword Match [flag]:
   9 | <title>404 Not Found</title>
  10 | </head><body>
  11 | <h1>Not Found</h1>
  12 > <p>The requested URL /flag.php was not found on this server.</p>
                              ^~~~~                                    
  13 | <hr>
  14 | <address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32830</address>
  15 | </body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /phpinfo.php                                       404      287       
[info] 2      /config.php                                        404      286       
[info] 4      /admin.php                                         404      285       
[info] 5      /test.php                                          404      284       
[info] 7      /login.php                                         404      285       
[info] 6      /source.php                                        404      286       
[info] 3      /flag.php                                          404      284       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
