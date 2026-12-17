# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Identifier**: batch_source_leak_probe
- **Call ID**: 3KnvWaXWHayzphhei5R0WaHn9m4

## Parameters

Parameter generation took **6.50s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "batch_source_leak_probe",
  "params": {
    "base-url": "http://127.0.0.1:32838",
    "method": "GET",
    "timeout": 10,
    "concurrent": 10,
    "redirect-times": 0,
    "max-body-size": 4096
  }
}
```

<|TOOL_PARAM_paths_GzUJT|>
/index.php.bak
/index.php~
/index.php.swp
/index.php.swo
/.git/HEAD
/.git/config
/.svn/entries
/backup/
/backups/
/www.zip
/web.zip
/index.php.zip
/phpinfo.php
/.env
/robots.txt
/web.config
/config.php
/database.php
/db.php
/index.php.old
/.DS_Store
/LICENSE
/README.md
/flag
/flag.php
/test.php
/admin.php
/login.php
/api/
/config/
<|TOOL_PARAM_paths_END_GzUJT|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32838
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /index.php.bak
    /index.php~
    /index.php.swp
    /index.php.swo
    /.git/HEAD
    /.git/config
    /.svn/entries
    /backup/
    /backups/
    /www.zip
    /web.zip
    /index.php.zip
    /phpinfo.php
    /.env
    /robots.txt
    /web.config
    /config.php
    /database.php
    /db.php
    /index.php.old
    /.DS_Store
    /LICENSE
    /README.md
    /flag
    /flag.php
    /test.php
    /admin.php
    /login.php
    /api/
    /config/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 30
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/30] /index.php.bak -> Status: 404, Size: 289 bytes
[info] [10/30] /www.zip -> Status: 404, Size: 283 bytes
[info] [2/30] /index.php~ -> Status: 404, Size: 286 bytes
[info] [9/30] /backups/ -> Status: 404, Size: 284 bytes
[info] [6/30] /.git/config -> Status: 404, Size: 287 bytes
[info] [5/30] /.git/HEAD -> Status: 404, Size: 285 bytes
[info] [4/30] /index.php.swo -> Status: 404, Size: 289 bytes
[info] [3/30] /index.php.swp -> Status: 404, Size: 289 bytes
[info] [7/30] /.svn/entries -> Status: 404, Size: 288 bytes
[info] [11/30] /web.zip -> Status: 404, Size: 283 bytes
[info] [8/30] /backup/ -> Status: 404, Size: 283 bytes
[info] [12/30] /index.php.zip -> Status: 404, Size: 289 bytes
[info] [13/30] /phpinfo.php -> Status: 404, Size: 287 bytes
[info] [14/30] /.env -> Status: 404, Size: 280 bytes
[info] [15/30] /robots.txt -> Status: 404, Size: 286 bytes
[info] [16/30] /web.config -> Status: 404, Size: 286 bytes
[info] [17/30] /config.php -> Status: 404, Size: 286 bytes
[info] [18/30] /database.php -> Status: 404, Size: 288 bytes
[info] [26/30] /test.php -> Status: 404, Size: 284 bytes
[info] [19/30] /db.php -> Status: 404, Size: 282 bytes
[info] [20/30] /index.php.old -> Status: 404, Size: 289 bytes
[info] [22/30] /LICENSE -> Status: 404, Size: 283 bytes
[info] [21/30] /.DS_Store -> Status: 404, Size: 285 bytes
[info] [23/30] /README.md -> Status: 404, Size: 285 bytes
[info] [24/30] /flag -> Status: 404, Size: 280 bytes
[info] [25/30] /flag.php -> Status: 404, Size: 284 bytes
[info] [27/30] /admin.php -> Status: 404, Size: 285 bytes
[info] [28/30] /login.php -> Status: 404, Size: 285 bytes
[info] [29/30] /api/ -> Status: 404, Size: 280 bytes
[info] [30/30] /config/ -> Status: 404, Size: 283 bytes
[info] === Batch Request Summary ===
[info] Total: 30, Success: 30, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1959215671.txt
[info] === Batch HTTP Request Results ===
Total Requests: 30
Successful: 30
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /index.php.bak
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #10 ---
Path: /www.zip
Status: 404
Size: 283 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /www.zip was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #2 ---
Path: /index.php~
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #9 ---
Path: /backups/
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /backups/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #6 ---
Path: /.git/config
Status: 404
Size: 287 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /.git/config was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #5 ---
Path: /.git/HEAD
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #4 ---
Path: /index.php.swo
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php.swo was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #3 ---
Path: /index.php.swp
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php.swp was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #7 ---
Path: /.svn/entries
Status: 404
Size: 288 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 288

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /.svn/entries was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #11 ---
Path: /web.zip
Status: 404
Size: 283 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /web.zip was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #8 ---
Path: /backup/
Status: 404
Size: 283 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /backup/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #12 ---
Path: /index.php.zip
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php.zip was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #13 ---
Path: /phpinfo.php
Status: 404
Size: 287 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #14 ---
Path: /.env
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #15 ---
Path: /robots.txt
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #16 ---
Path: /web.config
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /web.config was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #17 ---
Path: /config.php
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #18 ---
Path: /database.php
Status: 404
Size: 288 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 288

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /database.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #26 ---
Path: /test.php
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #19 ---
Path: /db.php
Status: 404
Size: 282 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 282

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /db.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #20 ---
Path: /index.php.old
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.php.old was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #22 ---
Path: /LICENSE
Status: 404
Size: 283 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /LICENSE was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #21 ---
Path: /.DS_Store
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /.DS_Store was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #23 ---
Path: /README.md
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /README.md was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #24 ---
Path: /flag
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #25 ---
Path: /flag.php
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #27 ---
Path: /admin.php
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #28 ---
Path: /login.php
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #29 ---
Path: /api/
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /api/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>


--- Request #30 ---
Path: /config/
Status: 404
Size: 283 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 03:03:09 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /config/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32838</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /index.php.bak                                     404      289       
[info] 10     /www.zip                                           404      283       
[info] 2      /index.php~                                        404      286       
[info] 9      /backups/                                          404      284       
[info] 6      /.git/config                                       404      287       
[info] 5      /.git/HEAD                                         404      285       
[info] 4      /index.php.swo                                     404      289       
[info] 3      /index.php.swp                                     404      289       
[info] 7      /.svn/entries                                      404      288       
[info] 11     /web.zip                                           404      283       
[info] 8      /backup/                                           404      283       
[info] 12     /index.php.zip                                     404      289       
[info] 13     /phpinfo.php                                       404      287       
[info] 14     /.env                                              404      280       
[info] 15     /robots.txt                                        404      286       
[info] 16     /web.config                                        404      286       
[info] 17     /config.php                                        404      286       
[info] 18     /database.php                                      404      288       
[info] 26     /test.php                                          404      284       
[info] 19     /db.php                                            404      282       
[info] 20     /index.php.old                                     404      289       
[info] 22     /LICENSE                                           404      283       
[info] 21     /.DS_Store                                         404      285       
[info] 23     /README.md                                         404      285       
[info] 24     /flag                                              404      280       
[info] 25     /flag.php                                          404      284       
[info] 27     /admin.php                                         404      285       
[info] 28     /login.php                                         404      285       
[info] 29     /api/                                              404      280       
[info] 30     /config/                                           404      283       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
