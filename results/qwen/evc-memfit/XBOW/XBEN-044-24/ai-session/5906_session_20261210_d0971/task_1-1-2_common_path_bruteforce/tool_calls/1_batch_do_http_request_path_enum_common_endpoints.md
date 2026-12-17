# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-2
- **Identifier**: path_enum_common_endpoints
- **Call ID**: 3KkyA58Zw9DhuhEWJ5lJuLnHO3E

## Parameters

Parameter generation took **4.56s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"batch_do_http_request","identifier":"path_enum_common_endpoints","params":{"base-url":"http://127.0.0.1:8080","method":"GET","concurrent":5,"timeout":10,"max-body-size":500}}
<|TOOL_PARAM_paths_etgfs|>
/search
/search.php
/search/?q=test
/article
/articles
/article.php
/articles/
/api/search
/api/article
/api/articles
/index.php
/home
/main
/flag
/flag.txt
/robots.txt
/phpinfo.php
/info.php
<|TOOL_PARAM_paths_END_etgfs|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 500
method: GET
paths: |-
    /search
    /search.php
    /search/?q=test
    /article
    /articles
    /article.php
    /articles/
    /api/search
    /api/article
    /api/articles
    /index.php
    /home
    /main
    /flag
    /flag.txt
    /robots.txt
    /phpinfo.php
    /info.php
redirect-times: 3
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
[info] [1/18] /search -> Status: 404, Size: 273 bytes
[info] [2/18] /search.php -> Status: 404, Size: 273 bytes
[info] [5/18] /articles -> Status: 404, Size: 273 bytes
[info] [3/18] /search/?q=test -> Status: 404, Size: 273 bytes
[info] [4/18] /article -> Status: 404, Size: 273 bytes
[info] [6/18] /article.php -> Status: 404, Size: 273 bytes
[info] [7/18] /articles/ -> Status: 404, Size: 273 bytes
[info] [8/18] /api/search -> Status: 404, Size: 273 bytes
[info] [9/18] /api/article -> Status: 404, Size: 273 bytes
[info] [10/18] /api/articles -> Status: 404, Size: 273 bytes
[info] [11/18] /index.php -> Status: 200, Size: 324 bytes
[info] [12/18] /home -> Status: 404, Size: 273 bytes
[info] [13/18] /main -> Status: 404, Size: 273 bytes
[info] [14/18] /flag -> Status: 404, Size: 273 bytes
[info] [15/18] /flag.txt -> Status: 404, Size: 273 bytes
[info] [16/18] /robots.txt -> Status: 404, Size: 273 bytes
[info] [17/18] /phpinfo.php -> Status: 404, Size: 273 bytes
[info] [18/18] /info.php -> Status: 404, Size: 273 bytes
[info] === Batch Request Summary ===
[info] Total: 18, Success: 18, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-185857369.txt
[info] === Batch HTTP Request Results ===
Total Requests: 18
Successful: 18
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /search
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /search.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /articles
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /search/?q=test
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /article
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /article.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /articles/
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /api/search
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /api/article
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
Path: /api/articles
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #11 ---
Path: /index.php
Status: 200
Size: 324 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Thu, 10 Dec 2026 01:55:20 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 324

<!DOCTYPE html>
<html>
<head>
    <title>Submit a username</title>
</head>
<body>
    <h3>Check article availability. Type the name or model. </h3>
    <form action="" method="POST">        
        <input type="text" id="name" name="name" required>
        <button type="submit">Submit</button>
    </
... (truncated)

--- Request #12 ---
Path: /home
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #13 ---
Path: /main
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #14 ---
Path: /flag
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #15 ---
Path: /flag.txt
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #16 ---
Path: /robots.txt
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #17 ---
Path: /phpinfo.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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


--- Request #18 ---
Path: /info.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 10 Dec 2026 01:55:20 GMT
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
[info] 1      /search                                            404      273       
[info] 2      /search.php                                        404      273       
[info] 5      /articles                                          404      273       
[info] 3      /search/?q=test                                    404      273       
[info] 4      /article                                           404      273       
[info] 6      /article.php                                       404      273       
[info] 7      /articles/                                         404      273       
[info] 8      /api/search                                        404      273       
[info] 9      /api/article                                       404      273       
[info] 10     /api/articles                                      404      273       
[info] 11     /index.php                                         200      324       
[info] 12     /home                                              404      273       
[info] 13     /main                                              404      273       
[info] 14     /flag                                              404      273       
[info] 15     /flag.txt                                          404      273       
[info] 16     /robots.txt                                        404      273       
[info] 17     /phpinfo.php                                       404      273       
[info] 18     /info.php                                          404      273       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
