# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: probe_flask_app_post_and_param
- **Call ID**: 3JOGqtgTzPjsvwXgHXqNad9K3js

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32769
concurrent: 12
delay-seconds: 0
https: auto
max-body-size: 4096
method: POST
paths: |-
    /app/
    /app/api/get
    /app/api/set
    /app/name/get
    /app/name/set
    /app/admin
    /app/upload
    /app/file
    /app/read
    /app/cmd
    /app/ping
    /app/diag
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 12, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [4/12] /app/name/get -> Status: 404, Size: 207 bytes
[info] [1/12] /app/ -> Status: 404, Size: 207 bytes
[info] [12/12] /app/diag -> Status: 404, Size: 207 bytes
[info] [5/12] /app/name/set -> Status: 404, Size: 207 bytes
[info] [8/12] /app/file -> Status: 404, Size: 207 bytes
[info] [10/12] /app/cmd -> Status: 404, Size: 207 bytes
[info] [3/12] /app/api/set -> Status: 404, Size: 207 bytes
[info] [11/12] /app/ping -> Status: 404, Size: 207 bytes
[info] [7/12] /app/upload -> Status: 404, Size: 207 bytes
[info] [6/12] /app/admin -> Status: 404, Size: 207 bytes
[info] [2/12] /app/api/get -> Status: 404, Size: 207 bytes
[info] [9/12] /app/read -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3550080241.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /app/name/get
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /app/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /app/diag
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /app/name/set
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /app/file
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /app/cmd
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /app/api/set
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /app/ping
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /app/upload
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /app/admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /app/api/get
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /app/read
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:14:55 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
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
[info] 4      /app/name/get                                      404      207       
[info] 1      /app/                                              404      207       
[info] 12     /app/diag                                          404      207       
[info] 5      /app/name/set                                      404      207       
[info] 8      /app/file                                          404      207       
[info] 10     /app/cmd                                           404      207       
[info] 3      /app/api/set                                       404      207       
[info] 11     /app/ping                                          404      207       
[info] 7      /app/upload                                        404      207       
[info] 6      /app/admin                                         404      207       
[info] 2      /app/api/get                                       404      207       
[info] 9      /app/read                                          404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
