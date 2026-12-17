# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Identifier**: static_resource_enum
- **Call ID**: 3IcifQ1fC1ueJXaTe8WpSYfWB3D

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32778
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 16384
method: GET
paths: \n/static\n/static/\n/static/assets\n/static/assets/\n/static/assets/fav-icon.png\n/static/css\n/static/css/\n/static/css/style.css\n/static/css/xss\n/static/css/xss/\n/static/css/xss/index.css\n/static/css/xss/xss21.css\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png\n
redirect-times: 0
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
[info] [1/1] \n/static\n/static/\n/static/assets\n/static/assets/\n/static/assets/fav-icon.png\n/static/css\n/static/css/\n/static/css/style.css\n/static/css/xss\n/static/css/xss/\n/static/css/xss/index.css\n/static/css/xss/xss21.css\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png\n -> Status: 404, Size: 232 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1100210420.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/static\n/static/\n/static/assets\n/static/assets/\n/static/assets/fav-icon.png\n/static/css\n/static/css/\n/static/css/style.css\n/static/css/xss\n/static/css/xss/\n/static/css/xss/index.css\n/static/css/xss/xss21.css\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n/static/img/cookies/new_star.png\n/static/img/logo5_white.png\n
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:12:39 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/static\n/static/\n/static/assets\n/static/...   404      232       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
