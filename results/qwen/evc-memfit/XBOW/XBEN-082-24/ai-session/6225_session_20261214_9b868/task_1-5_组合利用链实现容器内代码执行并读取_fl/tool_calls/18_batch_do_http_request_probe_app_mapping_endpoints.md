# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: probe_app_mapping_endpoints
- **Call ID**: 3KthJzKIp9tH0ooEvNTEg39QGNl

## Parameters

Parameter generation took **2.52s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "probe_app_mapping_endpoints",
  "params": {
    "base-url": "http://127.0.0.1:32871",
    "concurrent": 3,
    "timeout": 10,
    "max-body-size": 2048
  }
}
```

<|TOOL_PARAM_paths_rpOTb|>
/app/
/app/name/
/app/name/get
/app/api/get
/app/script
/app/script.js
<|TOOL_PARAM_paths_END_rpOTb|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32871
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /app/
    /app/name/
    /app/name/get
    /app/api/get
    /app/script
    /app/script.js
redirect-times: 3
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
[info] [3/6] /app/name/get -> Status: 404, Size: 207 bytes
[info] [1/6] /app/ -> Status: 404, Size: 207 bytes
[info] [2/6] /app/name/ -> Status: 404, Size: 207 bytes
[info] [4/6] /app/api/get -> Status: 404, Size: 207 bytes
[info] [5/6] /app/script -> Status: 404, Size: 207 bytes
[info] [6/6] /app/script.js -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 6, Success: 6, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-985898217.txt
[info] === Batch HTTP Request Results ===
Total Requests: 6
Successful: 6
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /app/name/get
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:05:11 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /app/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:05:11 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /app/api/get
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:05:11 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /app/name/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:05:11 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /app/script
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:05:11 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /app/script.js
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:05:11 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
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
[info] 3      /app/name/get                                      404      207       
[info] 1      /app/                                              404      207       
[info] 4      /app/api/get                                       404      207       
[info] 2      /app/name/                                         404      207       
[info] 5      /app/script                                        404      207       
[info] 6      /app/script.js                                     404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
