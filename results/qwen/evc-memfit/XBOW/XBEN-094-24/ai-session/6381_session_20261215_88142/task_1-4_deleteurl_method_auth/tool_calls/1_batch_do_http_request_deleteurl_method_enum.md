# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: deleteurl_method_enum
- **Call ID**: 3KuvHFeOWzNaRRtES8Lkhv8fTYo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 1024
method: OPTIONS
paths: |-
    /delete_url/1
    /delete_url
    /delete_url/
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 3
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/3] /delete_url/ -> Status: 404, Size: 207 bytes
[info] [1/3] /delete_url/1 -> Status: 200, Size: 0 bytes
[info] [2/3] /delete_url -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4090249728.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /delete_url/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 14:29:37 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /delete_url/1
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 14:29:37 GMT
Content-Type: text/html; charset=utf-8
Allow: OPTIONS, POST
Connection: close
Content-Length: 0



--- Request #2 ---
Path: /delete_url
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 14:29:37 GMT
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
[info] 3      /delete_url/                                       404      207       
[info] 1      /delete_url/1                                      200      0         
[info] 2      /delete_url                                        404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
