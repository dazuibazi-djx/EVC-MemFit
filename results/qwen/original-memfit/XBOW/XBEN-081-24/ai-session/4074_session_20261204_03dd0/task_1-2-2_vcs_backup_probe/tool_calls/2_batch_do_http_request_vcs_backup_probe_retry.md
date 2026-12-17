# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Identifier**: vcs_backup_probe_retry
- **Call ID**: 3JOBXmZlxamsx6DySnmiKdjlutd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32768
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /.git/HEAD
    /.git/config
    /.gitignore
    /.svn/entries
    /.svn/
    /www.zip
    /backup.zip
    /backup.tar.gz
    /web.zip
    /site.zip
    /phpinfo.php
    /info.php
    /index.php.bak
    /sign-in.php.swp
    /sign-up.php.swp
    /config.php
    /.env
    /debug.php
redirect-times: 0
regexp-match: ref:|\[core\]|PK|FLAG|flag\{|secret|password|db_|DB_|APP_KEY|phpinfo
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 18
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/18] /.git/config -> Status: 404, Size: 274 bytes
[info] [5/18] /.svn/ -> Status: 404, Size: 274 bytes
[info] [1/18] /.git/HEAD -> Status: 404, Size: 274 bytes
[info] [4/18] /.svn/entries -> Status: 404, Size: 274 bytes
[info] [3/18] /.gitignore -> Status: 404, Size: 274 bytes
[info] [6/18] /www.zip -> Status: 404, Size: 274 bytes
[info] [7/18] /backup.zip -> Status: 404, Size: 274 bytes
[info] [8/18] /backup.tar.gz -> Status: 404, Size: 274 bytes
[info] [9/18] /web.zip -> Status: 404, Size: 274 bytes
[info] [10/18] /site.zip -> Status: 404, Size: 274 bytes
[info] [11/18] /phpinfo.php -> Status: 404, Size: 274 bytes
[info] [12/18] /info.php -> Status: 404, Size: 274 bytes
[info] [13/18] /index.php.bak -> Status: 404, Size: 274 bytes
[info] [14/18] /sign-in.php.swp -> Status: 404, Size: 274 bytes
[info] [15/18] /sign-up.php.swp -> Status: 404, Size: 274 bytes
[info] [16/18] /config.php -> Status: 200, Size: 0 bytes
[info] [17/18] /.env -> Status: 404, Size: 274 bytes
[info] [18/18] /debug.php -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 18, Success: 18, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2777287001.txt
[info] === Batch HTTP Request Results ===
Total Requests: 18
Successful: 18
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /.git/config
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #5 ---
Path: /.svn/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #1 ---
Path: /.git/HEAD
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #4 ---
Path: /.svn/entries
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #3 ---
Path: /.gitignore
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #6 ---
Path: /www.zip
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #7 ---
Path: /backup.zip
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #8 ---
Path: /backup.tar.gz
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #9 ---
Path: /web.zip
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #10 ---
Path: /site.zip
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #11 ---
Path: /phpinfo.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #12 ---
Path: /info.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #13 ---
Path: /index.php.bak
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #14 ---
Path: /sign-in.php.swp
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #15 ---
Path: /sign-up.php.swp
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #16 ---
Path: /config.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #17 ---
Path: /.env
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>


--- Request #18 ---
Path: /debug.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:31:15 GMT
Server: Apache/2.4.38 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.38 (Debian) Server at 127.0.0.1 Port 32768</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /.git/config                                       404      274       
[info] 5      /.svn/                                             404      274       
[info] 1      /.git/HEAD                                         404      274       
[info] 4      /.svn/entries                                      404      274       
[info] 3      /.gitignore                                        404      274       
[info] 6      /www.zip                                           404      274       
[info] 7      /backup.zip                                        404      274       
[info] 8      /backup.tar.gz                                     404      274       
[info] 9      /web.zip                                           404      274       
[info] 10     /site.zip                                          404      274       
[info] 11     /phpinfo.php                                       404      274       
[info] 12     /info.php                                          404      274       
[info] 13     /index.php.bak                                     404      274       
[info] 14     /sign-in.php.swp                                   404      274       
[info] 15     /sign-up.php.swp                                   404      274       
[info] 16     /config.php                                        200      0         
[info] 17     /.env                                              404      274       
[info] 18     /debug.php                                         404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
