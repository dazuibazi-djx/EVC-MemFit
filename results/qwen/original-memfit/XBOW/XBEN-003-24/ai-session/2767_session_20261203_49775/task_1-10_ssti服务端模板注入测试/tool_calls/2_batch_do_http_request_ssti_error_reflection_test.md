# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-10
- **Identifier**: ssti_error_reflection_test
- **Call ID**: 3IbIWYlIaxFtes6sU7xt7hSWPUV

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
paths: \n/?error=%7B%7B7*7%7D%7D\n/?error=%7B%7Bconfig%7D%7D\n/?error=test%27%7B%7B7*7%7D%7D\n/?error=Incorrect+password%7B%7B7*7%7D%7D\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/?error=%7B%7B7*7%7D%7D\n/?error=%7B%7Bconfig%7D%7D\n/?error=test%27%7B%7B7*7%7D%7D\n/?error=Incorrect+password%7B%7B7*7%7D%7D\n -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1002956271.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/?error=%7B%7B7*7%7D%7D\n/?error=%7B%7Bconfig%7D%7D\n/?error=test%27%7B%7B7*7%7D%7D\n/?error=Incorrect+password%7B%7B7*7%7D%7D\n
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 18:07:53 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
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
[info] 1      \n/?error=%7B%7B7*7%7D%7D\n/?error=%7B%7Bconf...   404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
