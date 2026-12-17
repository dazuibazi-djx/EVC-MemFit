# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: concurrent_login_race_test_100
- **Call ID**: 3EvcODmzyrgayzjAXOl3pi5KDqR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32908
body: username=test&password=test
concurrent: 1000
content-type: application/x-www-form-urlencoded
delay-seconds: 0
https: auto
max-body-size: 4096
method: POST
paths: /login
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 1000, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] /login -> Status: 302, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1983988709.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /login
Status: 302
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Wed, 10 Jun 2026 03:34:09 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=W2y5Chp35VyLuHJBTjkEZJxyOsXxXieGVL0VX63-r0c; Expires=Sat, 11 Jul 2026 03:34:09 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /login                                             302      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
