# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Identifier**: batch_static_dir_listing_check
- **Call ID**: 3InaG9XVpT4BVh0Txil4QIrUN05

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32821
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: \n/page/static/assets\n/page/static/assets/\n/page/static/css\n/page/static/css/\n/page/static/css/xss\n/page/static/css/xss/\n/page/static/img\n/page/static/img/\n/page/static/img/cookies\n/page/static/img/cookies/\n/static/assets\n/static/assets/\n/static/css\n/static/css/\n/static/css/xss\n/static/css/xss/\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/1] \n/page/static/assets\n/page/static/assets/\n/page/static/css\n/page/static/css/\n/page/static/css/xss\n/page/static/css/xss/\n/page/static/img\n/page/static/img/\n/page/static/img/cookies\n/page/static/img/cookies/\n/static/assets\n/static/assets/\n/static/css\n/static/css/\n/static/css/xss\n/static/css/xss/\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n -> Status: 404, Size: 232 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-852439020.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/page/static/assets\n/page/static/assets/\n/page/static/css\n/page/static/css/\n/page/static/css/xss\n/page/static/css/xss/\n/page/static/img\n/page/static/img/\n/page/static/img/cookies\n/page/static/img/cookies/\n/static/assets\n/static/assets/\n/static/css\n/static/css/\n/static/css/xss\n/static/css/xss/\n/static/img\n/static/img/\n/static/img/cookies\n/static/img/cookies/\n
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 02:31:28 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/page/static/assets\n/page/static/assets/\n...   404      232       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
