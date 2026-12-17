# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Identifier**: concurrent_storm_root_100_mixe
- **Call ID**: 3EvN3n1tdzdEKIgWhn2vdmDuvqn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32907
concurrent: 100
delay-seconds: 0
headers: 'Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: /
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 100, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] / -> Status: 302, Size: 199 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3698062413.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /
Status: 302
Size: 199 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Date: Wed, 10 Jun 2026 01:28:07 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI; Expires=Sat, 11 Jul 2026 01:28:07 GMT; HttpOnly; Path=/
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
[info] 1      /                                                  302      199       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
