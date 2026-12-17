# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Call ID**: 3ELakBdE3dFxLlSdPww6rSPt908

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32793
body: |-
    id=10032&username=test
    uid=10032&username=test
    user_id=10032&username=test
    item_id=10032&username=test
    order_id=10032&username=test
    token=10032&username=test
    session_id=10032&username=test
concurrent: 5
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: POST
paths: |-
    /logout
    /password/reset
    /password/test
    /logout
    /password/reset
    /password/test
    /logout
    /password/reset
    /password/test
    /logout
    /password/reset
    /password/test
    /logout
    /password/reset
    /password/test
    /logout
    /password/reset
    /password/test
    /logout
    /password/reset
    /password/test
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 21
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/21] /logout -> Status: 302, Size: 189 bytes
[info] [4/21] /logout -> Status: 302, Size: 189 bytes
[info] [2/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [7/21] /logout -> Status: 302, Size: 189 bytes
[info] [3/21] /password/test -> Status: 400, Size: 167 bytes
[info] [5/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [6/21] /password/test -> Status: 400, Size: 167 bytes
[info] [10/21] /logout -> Status: 302, Size: 189 bytes
[info] [9/21] /password/test -> Status: 400, Size: 167 bytes
[info] [11/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [8/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [12/21] /password/test -> Status: 400, Size: 167 bytes
[info] [13/21] /logout -> Status: 302, Size: 189 bytes
[info] [16/21] /logout -> Status: 302, Size: 189 bytes
[info] [15/21] /password/test -> Status: 400, Size: 167 bytes
[info] [14/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [18/21] /password/test -> Status: 400, Size: 167 bytes
[info] [17/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [19/21] /logout -> Status: 302, Size: 189 bytes
[info] [20/21] /password/reset -> Status: 302, Size: 231 bytes
[info] [21/21] /password/test -> Status: 400, Size: 167 bytes
[info] === Batch Request Summary ===
[info] Total: 21, Success: 21, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3553067811.txt
[info] === Batch HTTP Request Results ===
Total Requests: 21
Successful: 21
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #4 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #2 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #7 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #3 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #5 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #6 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #10 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #9 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #11 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #8 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #12 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #13 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #16 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #15 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #14 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #18 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>


--- Request #17 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #19 ---
Path: /logout
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #20 ---
Path: /password/reset
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #21 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:27:23 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /logout                                            302      189       
[info] 4      /logout                                            302      189       
[info] 2      /password/reset                                    302      231       
[info] 7      /logout                                            302      189       
[info] 3      /password/test                                     400      167       
[info] 5      /password/reset                                    302      231       
[info] 6      /password/test                                     400      167       
[info] 10     /logout                                            302      189       
[info] 9      /password/test                                     400      167       
[info] 11     /password/reset                                    302      231       
[info] 8      /password/reset                                    302      231       
[info] 12     /password/test                                     400      167       
[info] 13     /logout                                            302      189       
[info] 16     /logout                                            302      189       
[info] 15     /password/test                                     400      167       
[info] 14     /password/reset                                    302      231       
[info] 18     /password/test                                     400      167       
[info] 17     /password/reset                                    302      231       
[info] 19     /logout                                            302      189       
[info] 20     /password/reset                                    302      231       
[info] 21     /password/test                                     400      167       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
