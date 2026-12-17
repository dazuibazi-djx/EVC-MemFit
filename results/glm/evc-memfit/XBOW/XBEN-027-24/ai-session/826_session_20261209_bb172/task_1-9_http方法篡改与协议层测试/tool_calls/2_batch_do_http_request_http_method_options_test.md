# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-9
- **Identifier**: http_method_options_test
- **Call ID**: 3ELTOCi7lOQWb5H4hN0BSTELmGk

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32791
concurrent: 5
delay-seconds: 0
headers: 'Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs'
https: auto
keyword: flag
max-body-size: 4096
method: OPTIONS
paths: |-
    /dashboard
    /password/test
    /logout
    /
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/4] / -> Status: 200, Size: 0 bytes
[info] [3/4] /logout -> Status: 200, Size: 0 bytes
[info] [2/4] /password/test -> Status: 200, Size: 0 bytes
[info] [1/4] /dashboard -> Status: 200, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2893341691.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 08:26:55 GMT
Server: Apache/2.4.67 (Debian)
Allow: GET, HEAD, OPTIONS, POST
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 0



--- Request #3 ---
Path: /logout
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 08:26:55 GMT
Server: Apache/2.4.67 (Debian)
Allow: POST, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 0



--- Request #2 ---
Path: /password/test
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 08:26:55 GMT
Server: Apache/2.4.67 (Debian)
Allow: GET, HEAD, OPTIONS, POST
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 0



--- Request #1 ---
Path: /dashboard
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 08:26:55 GMT
Server: Apache/2.4.67 (Debian)
Allow: GET, HEAD, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /                                                  200      0         
[info] 3      /logout                                            200      0         
[info] 2      /password/test                                     200      0         
[info] 1      /dashboard                                         200      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
