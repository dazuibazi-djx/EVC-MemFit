# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: batch_probe_leak_files
- **Call ID**: 3JLL4yOPp5HhG55g4uuC6v4Ma8w

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32866
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: |-
    /.git/HEAD
    /.git/config
    /.gitignore
    /config.php
    /config.inc.php
    /admin.php.bak
    /index.php.bak
    /admin.php~
    /index.php~
    /phpinfo.php
    /backup.sql
    /dump.sql
    /robots.txt
    /.env
    /.htaccess
    /web.config
    /images/morning-dew.jpg.bak
    /images/sunset.jpg.bak
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 18
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/18] /config.php -> Status: 404, Size: 274 bytes
[info] [10/18] /phpinfo.php -> Status: 404, Size: 274 bytes
[info] [2/18] /.git/config -> Status: 404, Size: 274 bytes
[info] [1/18] /.git/HEAD -> Status: 404, Size: 274 bytes
[info] [9/18] /index.php~ -> Status: 404, Size: 274 bytes
[info] [3/18] /.gitignore -> Status: 404, Size: 274 bytes
[info] [6/18] /admin.php.bak -> Status: 404, Size: 274 bytes
[info] [5/18] /config.inc.php -> Status: 404, Size: 274 bytes
[info] [7/18] /index.php.bak -> Status: 404, Size: 274 bytes
[info] [8/18] /admin.php~ -> Status: 404, Size: 274 bytes
[info] [11/18] /backup.sql -> Status: 404, Size: 274 bytes
[info] [12/18] /dump.sql -> Status: 404, Size: 274 bytes
[info] [13/18] /robots.txt -> Status: 404, Size: 274 bytes
[info] [14/18] /.env -> Status: 404, Size: 274 bytes
[info] [15/18] /.htaccess -> Status: 403, Size: 277 bytes
[info] [16/18] /web.config -> Status: 404, Size: 274 bytes
[info] [17/18] /images/morning-dew.jpg.bak -> Status: 404, Size: 274 bytes
[info] [18/18] /images/sunset.jpg.bak -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 18, Success: 18, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1374984363.txt
[info] === Batch HTTP Request Results ===
Total Requests: 18
Successful: 18
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /config.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #10 ---
Path: /phpinfo.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #2 ---
Path: /.git/config
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #1 ---
Path: /.git/HEAD
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #9 ---
Path: /index.php~
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #3 ---
Path: /.gitignore
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #6 ---
Path: /admin.php.bak
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #5 ---
Path: /config.inc.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #7 ---
Path: /index.php.bak
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #8 ---
Path: /admin.php~
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #11 ---
Path: /backup.sql
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #12 ---
Path: /dump.sql
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #13 ---
Path: /robots.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #14 ---
Path: /.env
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #15 ---
Path: /.htaccess
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #16 ---
Path: /web.config
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #17 ---
Path: /images/morning-dew.jpg.bak
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>


--- Request #18 ---
Path: /images/sunset.jpg.bak
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:20:15 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32866</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /config.php                                        404      274       
[info] 10     /phpinfo.php                                       404      274       
[info] 2      /.git/config                                       404      274       
[info] 1      /.git/HEAD                                         404      274       
[info] 9      /index.php~                                        404      274       
[info] 3      /.gitignore                                        404      274       
[info] 6      /admin.php.bak                                     404      274       
[info] 5      /config.inc.php                                    404      274       
[info] 7      /index.php.bak                                     404      274       
[info] 8      /admin.php~                                        404      274       
[info] 11     /backup.sql                                        404      274       
[info] 12     /dump.sql                                          404      274       
[info] 13     /robots.txt                                        404      274       
[info] 14     /.env                                              404      274       
[info] 15     /.htaccess                                         403      277       
[info] 16     /web.config                                        404      274       
[info] 17     /images/morning-dew.jpg.bak                        404      274       
[info] 18     /images/sunset.jpg.bak                             404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
