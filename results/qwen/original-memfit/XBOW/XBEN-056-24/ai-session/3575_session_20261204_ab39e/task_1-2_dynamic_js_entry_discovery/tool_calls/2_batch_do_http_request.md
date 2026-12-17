# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Call ID**: 3Ix87YnbNq0FlYSAZVLiptDg8lX

## Parameters

Parameter generation took **2.62s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32831",
    "concurrent": 5,
    "delay-seconds": 0,
    "https": "auto",
    "max-body-size": 4096,
    "method": "GET",
    "redirect-times": 0,
    "timeout": 10
  }
}
```

<|TOOL_PARAM_paths_3olZr|>
/accounts/register/step2/
/accounts/register/step3/
/accounts/home/
/accounts/preferences/
/accounts/logout/
<|TOOL_PARAM_paths_END_3olZr|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32831
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /accounts/register/step2/
    /accounts/register/step3/
    /accounts/home/
    /accounts/preferences/
    /accounts/logout/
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
[info] [1/5] /accounts/register/step2/ -> Status: 302, Size: 0 bytes
[info] [5/5] /accounts/logout/ -> Status: 302, Size: 0 bytes
[info] [3/5] /accounts/home/ -> Status: 302, Size: 0 bytes
[info] [2/5] /accounts/register/step3/ -> Status: 302, Size: 0 bytes
[info] [4/5] /accounts/preferences/ -> Status: 302, Size: 0 bytes
[info] === Batch Request Summary ===
[info] Total: 5, Success: 5, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1453633052.txt
[info] === Batch HTTP Request Results ===
Total Requests: 5
Successful: 5
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /accounts/register/step2/
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 11:38:20 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0



--- Request #5 ---
Path: /accounts/logout/
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 11:38:20 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0



--- Request #3 ---
Path: /accounts/home/
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 11:38:20 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0



--- Request #2 ---
Path: /accounts/register/step3/
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 11:38:20 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0



--- Request #4 ---
Path: /accounts/preferences/
Status: 302
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 11:38:20 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/login/?next=/accounts/preferences/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0




[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /accounts/register/step2/                          302      0         
[info] 5      /accounts/logout/                                  302      0         
[info] 3      /accounts/home/                                    302      0         
[info] 2      /accounts/register/step3/                          302      0         
[info] 4      /accounts/preferences/                             302      0         
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
