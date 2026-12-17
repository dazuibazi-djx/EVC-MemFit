# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: probe_flag_endpoints_batch
- **Call ID**: 3IoAkx2mn557WxpDers7e0tKWpq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32824
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: \n/page?name=%3Cbody%20onload%3Dalert%28%27XSS%27%29%3E\n/page/\n/success\n/win\n/answer\n/flag\n/api/flag\n/getflag\n/xss22\n/dalgon\n/home\n/score\n/result\n/check\n/verify\n
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 1
[info] Concurrency: 5, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [1/1] \n/page?name=%3Cbody%20onload%3Dalert%28%27XSS%27%29%3E\n/page/\n/success\n/win\n/answer\n/flag\n/api/flag\n/getflag\n/xss22\n/dalgon\n/home\n/score\n/result\n/check\n/verify\n -> Status: 404, Size: 232 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1158513403.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: \n/page?name=%3Cbody%20onload%3Dalert%28%27XSS%27%29%3E\n/page/\n/success\n/win\n/answer\n/flag\n/api/flag\n/getflag\n/xss22\n/dalgon\n/home\n/score\n/result\n/check\n/verify\n
Status: 404
Size: 232 bytes
HTTPS: false
Response:
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:31:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      \n/page?name=%3Cbody%20onload%3Dalert%28%27XS...   404      232       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
