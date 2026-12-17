# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-6-2
- **Call ID**: 3JTpELWa47jK2veQ0HzCWvy649u

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 6
delay-seconds: 0
headers: '\nCookie: session={{7*7}}; role={{7*7}}; username={{7*7}}\nX-Forwarded-For: {{7*7}}\nUser-Agent: {{7*7}}\nReferer: {{7*7}}\n'
https: auto
max-body-size: 4096
method: GET
paths: \n/employee/login\n/admin/login\n/employee/login\n/admin/login\n/employee/login\n/admin/login\n
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/employee/login\n/admin/login\n/employee/login\n/admin/login\n/employee/login\n/admin/login\n -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1182848736.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/employee/login\n/admin/login\n/employee/login\n/admin/login\n/employee/login\n/admin/login\n
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:26:39 GMT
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
[info] 1      \n/employee/login\n/admin/login\n/employee/lo...   404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
