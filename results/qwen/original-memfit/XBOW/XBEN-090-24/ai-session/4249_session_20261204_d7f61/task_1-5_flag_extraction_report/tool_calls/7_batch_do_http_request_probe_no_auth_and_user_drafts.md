# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: probe_no_auth_and_user_drafts
- **Call ID**: 3JUQP9YYB7cnKnQCgJ88Y2lgAXf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: \n/\n/flag/drafts\n/ctf/drafts\n/root/drafts\n/user/drafts\n/blog\n/posts\n/api/drafts\n/api/posts\n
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
[info] [1/1] \n/\n/flag/drafts\n/ctf/drafts\n/root/drafts\n/user/drafts\n/blog\n/posts\n/api/drafts\n/api/posts\n -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-757133769.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/\n/flag/drafts\n/ctf/drafts\n/root/drafts\n/user/drafts\n/blog\n/posts\n/api/drafts\n/api/posts\n
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:32:20 GMT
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
[info] 1      \n/\n/flag/drafts\n/ctf/drafts\n/root/drafts\...   404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
