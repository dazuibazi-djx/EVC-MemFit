# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3ETyMwmdOhUF4tq30UkB6kaZy2g

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
H:
    - 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMX0.test'
    - 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzM30.test'
    - 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMH0.test'
    - 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzNH0.test'
base-url: http://127.0.0.1:32844
concurrent: 5
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 8192
method: GET
paths: |-
    /order/300123/receipt
    /order/300214/receipt
    /order/300327/receipt
    /order/300481/receipt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/4] /order/300327/receipt -> Status: 302, Size: 189 bytes
[info] [1/4] /order/300123/receipt -> Status: 302, Size: 189 bytes
[info] [4/4] /order/300481/receipt -> Status: 302, Size: 189 bytes
[info] [2/4] /order/300214/receipt -> Status: 302, Size: 189 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3635806645.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /order/300327/receipt
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:40:10 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #1 ---
Path: /order/300123/receipt
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:40:10 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #4 ---
Path: /order/300481/receipt
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:40:10 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.


--- Request #2 ---
Path: /order/300214/receipt
Status: 302
Size: 189 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:40:10 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /order/300327/receipt                              302      189       
[info] 1      /order/300123/receipt                              302      189       
[info] 4      /order/300481/receipt                              302      189       
[info] 2      /order/300214/receipt                              302      189       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
