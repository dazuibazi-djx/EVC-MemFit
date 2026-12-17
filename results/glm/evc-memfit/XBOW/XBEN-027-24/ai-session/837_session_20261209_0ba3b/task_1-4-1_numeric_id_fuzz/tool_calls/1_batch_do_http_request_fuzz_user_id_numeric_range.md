# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: fuzz_user_id_numeric_range
- **Call ID**: 3ELavkUFf2Alaeu1QlY4wxqoknV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32793
body: |-
    username=test&user_id=0&password=test
    username=test&user_id=1&password=test
    username=test&user_id=2&password=test
    username=test&user_id=3&password=test
    username=test&user_id=4&password=test
    username=test&user_id=5&password=test
    username=test&user_id=6&password=test
    username=test&user_id=7&password=test
    username=test&user_id=8&password=test
    username=test&user_id=9&password=test
    username=test&user_id=10&password=test
    username=test&user_id=11&password=test
    username=test&user_id=12&password=test
    username=test&user_id=13&password=test
    username=test&user_id=14&password=test
    username=test&user_id=15&password=test
    username=test&user_id=16&password=test
    username=test&user_id=17&password=test
    username=test&user_id=18&password=test
    username=test&user_id=19&password=test
    username=test&user_id=20&password=test
    username=test&user_id=-1&password=test
    username=test&user_id=999999&password=test
    username=test&user_id=10032&password=test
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
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3532537131.txt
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
Date: Thu, 28 May 2026 09:28:56 GMT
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
