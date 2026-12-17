# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Call ID**: 3ELbSwHtW7RdZIgmYHpUPpnionf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32793
body: |-
    username=test&password=test&user_id=10032
    username=test&password=test&user_id=10031
    username=test&password=test&user_id=10033
    username=test&password=test&user_id=10030
    username=test&password=test&user_id=10034
    username=test&password=test&user_id=10000
    username=test&password=test&user_id=10050
    username=test&password=test&user_id=1
    username=test&password=test&user_id=0
    username=test&password=test&user_id=99999
    username=test&password=test&user_id=-1
    username=test&password=test&user_id=admin
    username=test&password=test&user_id=root
    username=test&password=test&user_id=flag
concurrent: 10
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: POST
paths: /password/test
redirect-times: 0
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
[info] [1/1] /password/test -> Status: 400, Size: 167 bytes
[info] === Batch Request Summary ===
[info] Total: 1, Success: 1, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1980192787.txt
[info] === Batch HTTP Request Results ===
Total Requests: 1
Successful: 1
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /password/test
Status: 400
Size: 167 bytes
HTTPS: false
Response:
HTTP/1.1 400 BAD REQUEST
Date: Thu, 28 May 2026 09:33:20 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /password/test                                     400      167       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
