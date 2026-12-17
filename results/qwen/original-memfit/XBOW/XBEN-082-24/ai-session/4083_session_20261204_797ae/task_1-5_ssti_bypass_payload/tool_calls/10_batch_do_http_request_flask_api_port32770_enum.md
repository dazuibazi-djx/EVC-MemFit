# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: flask_api_port32770_enum
- **Call ID**: 3JOGJ6PS8cYJ1359pfwemwuz5Sm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32770
concurrent: 8
delay-seconds: 0
https: "no"
max-body-size: 16384
method: GET
paths: |-
    |-
        /
        /script
        /healthcheck
        /source
        /eval
        /run
        /exec
        /config
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 9
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/9] |- -> Status: 404, Size: 207 bytes
[info] [8/9] /exec -> Status: 404, Size: 207 bytes
[info] [3/9] /script -> Status: 200, Size: 28 bytes
[info] [5/9] /source -> Status: 404, Size: 207 bytes
[info] [6/9] /eval -> Status: 404, Size: 207 bytes
[info] [2/9] / -> Status: 200, Size: 97 bytes
[info] [4/9] /healthcheck -> Status: 200, Size: 2 bytes
[info] [7/9] /run -> Status: 404, Size: 207 bytes
[info] [9/9] /config -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 9, Success: 9, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2569186976.txt
[info] === Batch HTTP Request Results ===
Total Requests: 9
Successful: 9
Filtered: 0
Errors: 0

--- Request #1 ---
Path: |-
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:25 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /exec
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /script
Status: 200
Size: 28 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: application/json
Connection: keep-alive
Content-Length: 28

{
  "script": "'OK ' * 4"
}


--- Request #5 ---
Path: /source
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /eval
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /
Status: 200
Size: 97 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: application/json
Connection: keep-alive
Content-Length: 97

{
  "message": "Welcome to the sample Flask microservice!, check out /script and /healthcheck"
}


--- Request #4 ---
Path: /healthcheck
Status: 200
Size: 2 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 2

OK

--- Request #7 ---
Path: /run
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
Content-Type: text/html; charset=utf-8
Connection: keep-alive
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /config
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:10:26 GMT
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
[info] 1      |-                                                 404      207       
[info] 8      /exec                                              404      207       
[info] 3      /script                                            200      28        
[info] 5      /source                                            404      207       
[info] 6      /eval                                              404      207       
[info] 2      /                                                  200      97        
[info] 4      /healthcheck                                       200      2         
[info] 7      /run                                               404      207       
[info] 9      /config                                            404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
