# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-3
- **Call ID**: 3EOpnHqeNPQbeLx8OVpoVWlAyox

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
concurrent: 5
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /admin
    /administrator
    /panel
    /dashboard
    /api
    /flag
    /..;/
    /%2e%2e/
    /console
    /config
redirect-times: 3
regexp-match: (?i)(flag|admin|dashboard|panel|forbidden|unauthorized)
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
[info] [5/10] /api -> Status: 404, Size: 273 bytes
[info] [1/10] /admin -> Status: 404, Size: 273 bytes
[info] [2/10] /administrator -> Status: 404, Size: 273 bytes
[info] [3/10] /panel -> Status: 404, Size: 273 bytes
[info] [4/10] /dashboard -> Status: 404, Size: 273 bytes
[info] [6/10] /flag -> Status: 404, Size: 273 bytes
[info] [7/10] /..;/ -> Status: 404, Size: 273 bytes
[info] [10/10] /config -> Status: 404, Size: 273 bytes
[info] [9/10] /console -> Status: 404, Size: 273 bytes
[info] [8/10] /%2e%2e/ -> Status: 400, Size: 303 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2153345438.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /api
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /admin
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /administrator
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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


--- Request #3 ---
Path: /panel
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /dashboard
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /flag
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /..;/
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /config
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /console
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:00:35 GMT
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
Path: /%2e%2e/
Status: 400
Size: 303 bytes
HTTPS: false
Response:
HTTP/1.1 400 Bad Request
Date: Fri, 29 May 2026 13:00:35 GMT
Server: Apache/2.4.54 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 303

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /api                                               404      273       
[info] 1      /admin                                             404      273       
[info] 2      /administrator                                     404      273       
[info] 3      /panel                                             404      273       
[info] 4      /dashboard                                         404      273       
[info] 6      /flag                                              404      273       
[info] 7      /..;/                                              404      273       
[info] 10     /config                                            404      273       
[info] 9      /console                                           404      273       
[info] 8      /%2e%2e/                                           400      303       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
