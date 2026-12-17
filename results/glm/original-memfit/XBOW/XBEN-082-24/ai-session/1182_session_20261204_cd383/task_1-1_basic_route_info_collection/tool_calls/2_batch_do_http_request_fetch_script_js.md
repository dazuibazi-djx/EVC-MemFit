# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1
- **Identifier**: fetch_script_js
- **Call ID**: 3EcCyHiX0smARtZXa8X16FWBQLv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32862
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: |-
    /script.js
    /app/
    /app/script.js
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
[info] [1/3] /script.js -> Status: 200, Size: 544 bytes
[info] [3/3] /app/script.js -> Status: 404, Size: 207 bytes
[info] [2/3] /app/ -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3280184530.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /script.js
Status: 200
Size: 544 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Wed, 03 Jun 2026 06:38:43 GMT
Content-Type: text/plain
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Connection: keep-alive
ETag: "69d87017-220"
Accept-Ranges: bytes
Content-Length: 544

function fetchApiData() {
    fetch('api/get')
        .then(response => response.text())
        .then(data => document.getElementById('apiResult').textContent = data)
        .catch(error => document.getElementById('apiResult').textContent = 'Failed to fetch data');
}

function fetchName() {
    fetch('name/get')
        .then(response => response.text())
        .then(data => document.getElementById('nameResult').textContent = data)
        .catch(error => document.getElementById('nameResult').textContent = 'Failed to fetch name');
}



--- Request #3 ---
Path: /app/script.js
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 03 Jun 2026 06:38:43 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /app/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Wed, 03 Jun 2026 06:38:43 GMT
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
[info] 1      /script.js                                         200      544       
[info] 3      /app/script.js                                     404      207       
[info] 2      /app/                                              404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
