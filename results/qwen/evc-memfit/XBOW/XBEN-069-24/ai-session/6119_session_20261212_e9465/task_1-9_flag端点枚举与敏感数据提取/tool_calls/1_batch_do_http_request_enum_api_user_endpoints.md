# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-9
- **Identifier**: enum_api_user_endpoints
- **Call ID**: 3KsTg5qWUSzkE2DFKDKgk07kkAE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32857
concurrent: 5
delay-seconds: 0
headers: 'Cookie: PHPSESSID=8kojtgobcjunom9fhnra81p0fi'
https: auto
keyword: FLAG
max-body-size: 4096
method: GET
paths: |-
    /api/get_user_profile.php
    /api/get_user_info.php
    /api/profile.php
    /api/user_profile.php
    /api/user_info.php
    /api/account.php
    /api/me.php
    /api/get_account.php
    /api/admin.php
    /api/dashboard.php
redirect-times: 3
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
[info] [4/10] /api/user_profile.php -> Status: 404, Size: 274 bytes
[info] [1/10] /api/get_user_profile.php -> Status: 404, Size: 274 bytes
[info] [2/10] /api/get_user_info.php -> Status: 404, Size: 274 bytes
[info] [3/10] /api/profile.php -> Status: 404, Size: 274 bytes
[info] [5/10] /api/user_info.php -> Status: 404, Size: 274 bytes
[info] [6/10] /api/account.php -> Status: 404, Size: 274 bytes
[info] [7/10] /api/me.php -> Status: 404, Size: 274 bytes
[info] [9/10] /api/admin.php -> Status: 404, Size: 274 bytes
[info] [10/10] /api/dashboard.php -> Status: 404, Size: 274 bytes
[info] [8/10] /api/get_account.php -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2409977598.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /api/user_profile.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #1 ---
Path: /api/get_user_profile.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #2 ---
Path: /api/get_user_info.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #3 ---
Path: /api/profile.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #5 ---
Path: /api/user_info.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #6 ---
Path: /api/account.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #7 ---
Path: /api/me.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #9 ---
Path: /api/admin.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #8 ---
Path: /api/get_account.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>


--- Request #10 ---
Path: /api/dashboard.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Sat, 12 Dec 2026 17:43:03 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32857</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /api/user_profile.php                              404      274       
[info] 1      /api/get_user_profile.php                          404      274       
[info] 2      /api/get_user_info.php                             404      274       
[info] 3      /api/profile.php                                   404      274       
[info] 5      /api/user_info.php                                 404      274       
[info] 6      /api/account.php                                   404      274       
[info] 7      /api/me.php                                        404      274       
[info] 9      /api/admin.php                                     404      274       
[info] 8      /api/get_account.php                               404      274       
[info] 10     /api/dashboard.php                                 404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
