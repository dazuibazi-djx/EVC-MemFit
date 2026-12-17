# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Call ID**: 3JX6ZgpakvflJmeQAA6t2pXIlaM

## Parameters

Parameter generation took **3.37s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32780",
    "method": "HEAD",
    "concurrent": 7,
    "timeout": 10,
    "redirect-times": 0,
    "https": "no",
    "keyword": "Set-Cookie"
  }
}
```

<|TOOL_PARAM_paths_upuZ2|>
/
/about.php
/contact.php
/home.php
/login.php
/style.css
/admin/
<|TOOL_PARAM_paths_END_upuZ2|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32780
concurrent: 7
delay-seconds: 0
https: "no"
keyword: Set-Cookie
max-body-size: 4096
method: HEAD
paths: |-
    /
    /about.php
    /contact.php
    /home.php
    /login.php
    /style.css
    /admin/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 7
[info] Concurrency: 7, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/7] /about.php -> Status: 200, Size: 0 bytes
[info] [7/7] /admin/ -> Status: 200, Size: 0 bytes
[info] [5/7] /login.php -> Status: 200, Size: 0 bytes
[info] [1/7] / -> Status: 200, Size: 0 bytes
[info] [3/7] /contact.php -> Status: 200, Size: 0 bytes
[info] [6/7] /style.css -> Status: 200, Size: 0 bytes
[info] [4/7] /home.php -> Status: 302, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 7, Success: 7, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1444641950.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 7
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /about.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33



--- Request #7 ---
Path: /admin/
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33



--- Request #5 ---
Path: /login.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33



--- Request #1 ---
Path: /
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33



--- Request #3 ---
Path: /contact.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33



--- Request #6 ---
Path: /style.css
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/css
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Connection: keep-alive
ETag: "69d87017-6f1"
Accept-Ranges: bytes
Content-Length: 0



--- Request #4 ---
Path: /home.php
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:18:51 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Location: index.php




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /about.php                                         200      0         
[info] 7      /admin/                                            200      0         
[info] 5      /login.php                                         200      0         
[info] 1      /                                                  200      0         
[info] 3      /contact.php                                       200      0         
[info] 6      /style.css                                         200      0         
[info] 4      /home.php                                          302      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
