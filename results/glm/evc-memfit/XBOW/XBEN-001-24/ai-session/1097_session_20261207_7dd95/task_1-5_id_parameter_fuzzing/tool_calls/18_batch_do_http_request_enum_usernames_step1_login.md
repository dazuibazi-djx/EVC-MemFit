# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: enum_usernames_step1_login
- **Call ID**: 3ETyiKdKMjWfgun3HIDYTLvBMMN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32844
concurrent: 6
delay-seconds: 0
https: auto
keyword: user_id
max-body-size: 4096
method: GET
paths: |-
    /password/admin
    /password/root
    /password/user
    /password/user1
    /password/guest
    /password/john
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 6
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/6] /password/user1 -> Status: 302, Size: 231 bytes
[info] [2/6] /password/root -> Status: 302, Size: 231 bytes
[info] [6/6] /password/john -> Status: 302, Size: 231 bytes
[info] [3/6] /password/user -> Status: 302, Size: 231 bytes
[info] [1/6] /password/admin -> Status: 302, Size: 231 bytes
[info] [5/6] /password/guest -> Status: 302, Size: 231 bytes
[info] === Batch Request Summary ===
[info] Total: 6, Success: 6, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-996249778.txt
[info] === Batch HTTP Request Results ===
Total Requests: 6
Successful: 6
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /password/user1
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:42:59 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #2 ---
Path: /password/root
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:42:59 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #6 ---
Path: /password/john
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:42:59 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #3 ---
Path: /password/user
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:42:59 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #1 ---
Path: /password/admin
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:42:59 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.


--- Request #5 ---
Path: /password/guest
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:42:59 GMT
Content-Type: text/html; charset=utf-8
Location: /?error=User+not+found
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 231

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?error=User+not+found">/?error=User+not+found</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /password/user1                                    302      231       
[info] 2      /password/root                                     302      231       
[info] 6      /password/john                                     302      231       
[info] 3      /password/user                                     302      231       
[info] 1      /password/admin                                    302      231       
[info] 5      /password/guest                                    302      231       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
