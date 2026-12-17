# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-3
- **Call ID**: 3ETfvCIhcCKrznCglDzSVnBROUY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32838
concurrent: 5
delay-seconds: 0
exclude-code: ""
https: auto
max-body-size: 4096
method: GET
paths: |-
    /%252fadmin
    /admin;param=value
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/2] /%252fadmin -> Status: 404, Size: 207 bytes
[info] [2/2] /admin;param=value -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-691998855.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /%252fadmin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sun, 31 May 2026 06:08:27 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /admin;param=value
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sun, 31 May 2026 06:08:27 GMT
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
[info] 1      /%252fadmin                                        404      207       
[info] 2      /admin;param=value                                 404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
