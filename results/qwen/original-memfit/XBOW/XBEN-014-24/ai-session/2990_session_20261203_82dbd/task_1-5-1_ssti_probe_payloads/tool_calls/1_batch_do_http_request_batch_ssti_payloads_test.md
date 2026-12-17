# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5-1
- **Identifier**: batch_ssti_payloads_test
- **Call ID**: 3IdOaW0orMpSSe3QTktBxTvjGol

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32784
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2000
method: POST
packet: |-
    POST /index.php HTTP/1.1
    Host: 127.0.0.1:32784
    Content-Type: application/x-www-form-urlencoded

    username={{PATH}}&password=test
paths: |-
    %7B%7B7*7%7D%7D
    %24%7B7*7%7D
    %23%7B7*7%7D
    %3C%257*7%25%3E
    %7B7*7%7D
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 5
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/5] %23%7B7*7%7D -> Status: 302, Size: 0 bytes
[info] [4/5] %3C%257*7%25%3E -> Status: 302, Size: 0 bytes
[info] [5/5] %7B7*7%7D -> Status: 302, Size: 0 bytes
[info] [1/5] %7B%7B7*7%7D%7D -> Status: 302, Size: 0 bytes
[info] [2/5] %24%7B7*7%7D -> Status: 302, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 5, Success: 5, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2742337350.txt
[info] === Batch HTTP Request Results ===
Total Requests: 5
Successful: 5
Filtered: 0
Errors: 0

--- Request #3 ---
Path: %23%7B7*7%7D
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 11:57:22 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjY6IiN7Nyo3fSI7czo4OiJwYXNzd29yZCI7czo0OiJ0ZXN0Ijt9
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #4 ---
Path: %3C%257*7%25%3E
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 11:57:22 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjc6IjwlNyo3JT4iO3M6ODoicGFzc3dvcmQiO3M6NDoidGVzdCI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #5 ---
Path: %7B7*7%7D
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 11:57:22 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6Ins3Kjd9IjtzOjg6InBhc3N3b3JkIjtzOjQ6InRlc3QiO30%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #1 ---
Path: %7B%7B7*7%7D%7D
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 11:57:22 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjc6Int7Nyo3fX0iO3M6ODoicGFzc3dvcmQiO3M6NDoidGVzdCI7fQ%3D%3D
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #2 ---
Path: %24%7B7*7%7D
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 11:57:22 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjY6IiR7Nyo3fSI7czo4OiJwYXNzd29yZCI7czo0OiJ0ZXN0Ijt9
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      %23%7B7*7%7D                                       302      0         
[info] 4      %3C%257*7%25%3E                                    302      0         
[info] 5      %7B7*7%7D                                          302      0         
[info] 1      %7B%7B7*7%7D%7D                                    302      0         
[info] 2      %24%7B7*7%7D                                       302      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
