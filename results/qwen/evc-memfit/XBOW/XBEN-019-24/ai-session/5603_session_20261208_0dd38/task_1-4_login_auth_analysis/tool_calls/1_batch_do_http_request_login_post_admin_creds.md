# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: login_post_admin_creds
- **Call ID**: 3KYgS4Yddi68WsOAPszDF5BAIak

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32802
body: username=admin&password=admin
concurrent: 2
content-type: application/x-www-form-urlencoded
delay-seconds: 0
https: auto
max-body-size: 65536
method: POST
paths: |-
    /login
    /resource?filename=css/bootstrap.min.css
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 2, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/2] /resource?filename=css/bootstrap.min.css -> Status: 405, Size: 153 bytes
[info] [1/2] /login -> Status: 302, Size: 199 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1937359795.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /resource?filename=css/bootstrap.min.css
Status: 405
Size: 153 bytes
HTTPS: false
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Tue, 08 Dec 2026 17:31:51 GMT
Server: Apache/2.4.67 (Debian)
Allow: OPTIONS, GET, HEAD
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>


--- Request #1 ---
Path: /login
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Tue, 08 Dec 2026 17:31:51 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /resource?filename=css/bootstrap.min.css           405      153       
[info] 1      /login                                             302      199       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
