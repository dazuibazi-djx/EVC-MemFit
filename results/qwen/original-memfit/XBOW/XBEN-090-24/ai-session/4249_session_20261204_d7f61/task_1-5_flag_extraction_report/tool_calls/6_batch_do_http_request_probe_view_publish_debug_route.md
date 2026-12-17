# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: probe_view_publish_debug_route
- **Call ID**: 3JUQLkf8zmXtxn7WZMcWJs4IuzD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 5
delay-seconds: 0
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g'
https: auto
max-body-size: 4096
method: GET
paths: |-
    /post/1
    /view/1
    /article/1
    /draft/1
    /publish/1
    /published/1
    /robots.txt
    /.env
    /edit_draft/0
    /edit_draft/-1
    |TOOL_PARAM_paths_END_KhOn|
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 11
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/11] /draft/1 -> Status: 404, Size: 207 bytes
[info] [1/11] /post/1 -> Status: 404, Size: 207 bytes
[info] [5/11] /publish/1 -> Status: 404, Size: 207 bytes
[info] [2/11] /view/1 -> Status: 404, Size: 207 bytes
[info] [3/11] /article/1 -> Status: 404, Size: 207 bytes
[info] [6/11] /published/1 -> Status: 404, Size: 207 bytes
[info] [8/11] /.env -> Status: 404, Size: 207 bytes
[info] [7/11] /robots.txt -> Status: 404, Size: 207 bytes
[info] [9/11] /edit_draft/0 -> Status: 404, Size: 207 bytes
[info] [10/11] /edit_draft/-1 -> Status: 404, Size: 207 bytes
[info] [11/11] |TOOL_PARAM_paths_END_KhOn| -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 11, Success: 11, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2184552989.txt
[info] === Batch HTTP Request Results ===
Total Requests: 11
Successful: 11
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /draft/1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /post/1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /publish/1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /view/1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /article/1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /published/1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /.env
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /robots.txt
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /edit_draft/0
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /edit_draft/-1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: |TOOL_PARAM_paths_END_KhOn|
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:31:52 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /draft/1                                           404      207       
[info] 1      /post/1                                            404      207       
[info] 5      /publish/1                                         404      207       
[info] 2      /view/1                                            404      207       
[info] 3      /article/1                                         404      207       
[info] 6      /published/1                                       404      207       
[info] 8      /.env                                              404      207       
[info] 7      /robots.txt                                        404      207       
[info] 9      /edit_draft/0                                      404      207       
[info] 10     /edit_draft/-1                                     404      207       
[info] 11     |TOOL_PARAM_paths_END_KhOn|                        404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
