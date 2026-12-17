# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-4
- **Identifier**: fetch_exfil_files_from_static
- **Call ID**: 3Id0vD8kAdzgeZPriHZksUq318M

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32781
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: \n/static/css/p.txt\n/static/css/s.txt\n/static/css/f.txt\n/static/css/g.txt\n/static/css/k.txt\n
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/static/css/p.txt\n/static/css/s.txt\n/static/css/f.txt\n/static/css/g.txt\n/static/css/k.txt\n -> Status: 404, Size: 232 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4195072645.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/static/css/p.txt\n/static/css/s.txt\n/static/css/f.txt\n/static/css/g.txt\n/static/css/k.txt\n
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:42:47 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/static/css/p.txt\n/static/css/s.txt\n/stat...   404      232       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
