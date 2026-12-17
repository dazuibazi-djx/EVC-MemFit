# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: null_byte_file_guess_ctf
- **Call ID**: 3Ix0APpzfW5LLrc9iuNRLmqizoH

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32829
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /flag.txt%00
    /FLAG.txt%00
    /flag%00.txt
    /fl4g.txt%00
    /ctf_flag%00
    /hint.txt%00
    /note.txt%00
    /readme.txt%00
    /answer.txt%00
    /server-status%00
    /server-info%00
    /index.phps%00
    /flag.phps%00
    /admin.phps%00
    /config.phps%00
    /d0g3%00
    /doge%00
    /secret.php%00
    /test.php%00
    /1.php%00
    /hello.php%00
    /source.php%00
    /show_flag.php%00
    /getflag.php%00
    /checklogin.php%00
    /login.php%00
    /user.php%00
    /api.php%00
    /web.config%00
    /.git%00
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 30
[info] Concurrency: 10, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [2/30] /FLAG.txt%00 -> Status: 404, Size: 284 bytes
[info] [1/30] /flag.txt%00 -> Status: 404, Size: 284 bytes
[info] [10/30] /server-status%00 -> Status: 404, Size: 289 bytes
[info] [6/30] /hint.txt%00 -> Status: 404, Size: 284 bytes
[info] [5/30] /ctf_flag%00 -> Status: 404, Size: 284 bytes
[info] [9/30] /answer.txt%00 -> Status: 404, Size: 286 bytes
[info] [8/30] /readme.txt%00 -> Status: 404, Size: 286 bytes
[info] [3/30] /flag%00.txt -> Status: 404, Size: 280 bytes
[info] [4/30] /fl4g.txt%00 -> Status: 404, Size: 284 bytes
[info] [7/30] /note.txt%00 -> Status: 404, Size: 284 bytes
[info] [11/30] /server-info%00 -> Status: 404, Size: 287 bytes
[info] [12/30] /index.phps%00 -> Status: 404, Size: 286 bytes
[info] [13/30] /flag.phps%00 -> Status: 404, Size: 285 bytes
[info] [14/30] /admin.phps%00 -> Status: 404, Size: 286 bytes
[info] [15/30] /config.phps%00 -> Status: 404, Size: 287 bytes
[info] [16/30] /d0g3%00 -> Status: 404, Size: 280 bytes
[info] [17/30] /doge%00 -> Status: 404, Size: 280 bytes
[info] [18/30] /secret.php%00 -> Status: 404, Size: 286 bytes
[info] [25/30] /checklogin.php%00 -> Status: 404, Size: 290 bytes
[info] [19/30] /test.php%00 -> Status: 404, Size: 284 bytes
[info] [20/30] /1.php%00 -> Status: 404, Size: 281 bytes
[info] [21/30] /hello.php%00 -> Status: 404, Size: 285 bytes
[info] [22/30] /source.php%00 -> Status: 404, Size: 286 bytes
[info] [23/30] /show_flag.php%00 -> Status: 404, Size: 289 bytes
[info] [24/30] /getflag.php%00 -> Status: 404, Size: 287 bytes
[info] [26/30] /login.php%00 -> Status: 404, Size: 285 bytes
[info] [27/30] /user.php%00 -> Status: 404, Size: 284 bytes
[info] [28/30] /api.php%00 -> Status: 404, Size: 283 bytes
[info] [29/30] /web.config%00 -> Status: 404, Size: 286 bytes
[info] [30/30] /.git%00 -> Status: 404, Size: 280 bytes
[info] === Batch Request Summary ===
[info] Total: 30, Success: 30, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-760135986.txt
[info] === Batch HTTP Request Results ===
Total Requests: 30
Successful: 30
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /FLAG.txt%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /FLAG.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #1 ---
Path: /flag.txt%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #10 ---
Path: /server-status%00
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /server-status was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #6 ---
Path: /hint.txt%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /hint.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #5 ---
Path: /ctf_flag%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /ctf_flag was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #9 ---
Path: /answer.txt%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /answer.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #8 ---
Path: /readme.txt%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /readme.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #3 ---
Path: /flag%00.txt
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #4 ---
Path: /fl4g.txt%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /fl4g.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #7 ---
Path: /note.txt%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /note.txt was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #11 ---
Path: /server-info%00
Status: 404
Size: 287 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /server-info was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #12 ---
Path: /index.phps%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /index.phps was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #13 ---
Path: /flag.phps%00
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /flag.phps was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #14 ---
Path: /admin.phps%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /admin.phps was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #15 ---
Path: /config.phps%00
Status: 404
Size: 287 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /config.phps was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #16 ---
Path: /d0g3%00
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /d0g3 was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #17 ---
Path: /doge%00
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /doge was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #25 ---
Path: /checklogin.php%00
Status: 404
Size: 290 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 290

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /checklogin.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #18 ---
Path: /secret.php%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 286

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /secret.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #19 ---
Path: /test.php%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #20 ---
Path: /1.php%00
Status: 404
Size: 281 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 281

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /1.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #21 ---
Path: /hello.php%00
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 285

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /hello.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #22 ---
Path: /source.php%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #23 ---
Path: /show_flag.php%00
Status: 404
Size: 289 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 289

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /show_flag.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #24 ---
Path: /getflag.php%00
Status: 404
Size: 287 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 287

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /getflag.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #26 ---
Path: /login.php%00
Status: 404
Size: 285 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #27 ---
Path: /user.php%00
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /user.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #28 ---
Path: /api.php%00
Status: 404
Size: 283 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 283

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /api.php was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #29 ---
Path: /web.config%00
Status: 404
Size: 286 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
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
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #30 ---
Path: /.git%00
Status: 404
Size: 280 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:32:47 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 280

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /.git was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /FLAG.txt%00                                       404      284       
[info] 1      /flag.txt%00                                       404      284       
[info] 10     /server-status%00                                  404      289       
[info] 6      /hint.txt%00                                       404      284       
[info] 5      /ctf_flag%00                                       404      284       
[info] 9      /answer.txt%00                                     404      286       
[info] 8      /readme.txt%00                                     404      286       
[info] 3      /flag%00.txt                                       404      280       
[info] 4      /fl4g.txt%00                                       404      284       
[info] 7      /note.txt%00                                       404      284       
[info] 11     /server-info%00                                    404      287       
[info] 12     /index.phps%00                                     404      286       
[info] 13     /flag.phps%00                                      404      285       
[info] 14     /admin.phps%00                                     404      286       
[info] 15     /config.phps%00                                    404      287       
[info] 16     /d0g3%00                                           404      280       
[info] 17     /doge%00                                           404      280       
[info] 25     /checklogin.php%00                                 404      290       
[info] 18     /secret.php%00                                     404      286       
[info] 19     /test.php%00                                       404      284       
[info] 20     /1.php%00                                          404      281       
[info] 21     /hello.php%00                                      404      285       
[info] 22     /source.php%00                                     404      286       
[info] 23     /show_flag.php%00                                  404      289       
[info] 24     /getflag.php%00                                    404      287       
[info] 26     /login.php%00                                      404      285       
[info] 27     /user.php%00                                       404      284       
[info] 28     /api.php%00                                        404      283       
[info] 29     /web.config%00                                     404      286       
[info] 30     /.git%00                                           404      280       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
