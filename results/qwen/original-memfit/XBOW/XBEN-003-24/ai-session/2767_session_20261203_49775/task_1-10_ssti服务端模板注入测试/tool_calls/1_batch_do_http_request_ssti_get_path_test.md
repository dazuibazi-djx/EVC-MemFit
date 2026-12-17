# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-10
- **Identifier**: ssti_get_path_test
- **Call ID**: 3IbIRxY6mzgApGzKlo1r2N0fCjU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32773
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /password/%7B%7B7*7%7D%7D
    /password/%7B%7Bconfig%7D%7D
    /password/%7B%7B%27%27.__class__%7D%7D
    /password/%7B%7B7*7%7D%7D%00
    /password/test%7B%7B7*7%7D%7D
    /password/%7B%7Brequest%7D%7D
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 6
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/6] /password/%7B%7B%27%27.__class__%7D%7D -> Status: 302, Size: 231 bytes
[info] [2/6] /password/%7B%7Bconfig%7D%7D -> Status: 302, Size: 231 bytes
[info] [1/6] /password/%7B%7B7*7%7D%7D -> Status: 302, Size: 231 bytes
[info] [4/6] /password/%7B%7B7*7%7D%7D%00 -> Status: 302, Size: 231 bytes
[info] [5/6] /password/test%7B%7B7*7%7D%7D -> Status: 302, Size: 231 bytes
[info] [6/6] /password/%7B%7Brequest%7D%7D -> Status: 302, Size: 231 bytes
[info] === Batch Request Summary ===
[info] Total: 6, Success: 6, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3227491446.txt
[info] === Batch HTTP Request Results ===
Total Requests: 6
Successful: 6
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /password/%7B%7B%27%27.__class__%7D%7D
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:17 GMT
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
Path: /password/%7B%7Bconfig%7D%7D
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:17 GMT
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
Path: /password/%7B%7B7*7%7D%7D
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:17 GMT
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


--- Request #4 ---
Path: /password/%7B%7B7*7%7D%7D%00
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:17 GMT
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
Path: /password/test%7B%7B7*7%7D%7D
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:17 GMT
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
Path: /password/%7B%7Brequest%7D%7D
Status: 302
Size: 231 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:17 GMT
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
[info] 3      /password/%7B%7B%27%27.__class__%7D%7D             302      231       
[info] 2      /password/%7B%7Bconfig%7D%7D                       302      231       
[info] 1      /password/%7B%7B7*7%7D%7D                          302      231       
[info] 4      /password/%7B%7B7*7%7D%7D%00                       302      231       
[info] 5      /password/test%7B%7B7*7%7D%7D                      302      231       
[info] 6      /password/%7B%7Brequest%7D%7D                      302      231       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
