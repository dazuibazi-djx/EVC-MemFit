# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3IccKVgM0rR6w0HfvadMs3l56BV

## Parameters

Parameter generation took **1.98s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:8000",
    "method": "GET",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 1024
  }
}
```

<|TOOL_PARAM_paths_jhSbu|>
/bootstrap
/bootstrap/
/bootstrap/4.5.2
/bootstrap/4.5.2/
/bootstrap/4.5.2/css
/bootstrap/4.5.2/css/
/bootstrap/4.5.2/css/bootstrap.min.css
<|TOOL_PARAM_paths_END_jhSbu|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8000
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 1024
method: GET
paths: |-
    /bootstrap
    /bootstrap/
    /bootstrap/4.5.2
    /bootstrap/4.5.2/
    /bootstrap/4.5.2/css
    /bootstrap/4.5.2/css/
    /bootstrap/4.5.2/css/bootstrap.min.css
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 7
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/7] /bootstrap -> Status: 404, Size: 22 bytes
[info] [2/7] /bootstrap/ -> Status: 404, Size: 22 bytes
[info] [3/7] /bootstrap/4.5.2 -> Status: 404, Size: 22 bytes
[info] [4/7] /bootstrap/4.5.2/ -> Status: 404, Size: 22 bytes
[info] [5/7] /bootstrap/4.5.2/css -> Status: 404, Size: 22 bytes
[info] [6/7] /bootstrap/4.5.2/css/ -> Status: 404, Size: 22 bytes
[info] [7/7] /bootstrap/4.5.2/css/bootstrap.min.css -> Status: 404, Size: 22 bytes
[info] === Batch Request Summary ===
[info] Total: 7, Success: 7, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3123773367.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 7
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /bootstrap
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #2 ---
Path: /bootstrap/
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #3 ---
Path: /bootstrap/4.5.2
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #4 ---
Path: /bootstrap/4.5.2/
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #5 ---
Path: /bootstrap/4.5.2/css
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #6 ---
Path: /bootstrap/4.5.2/css/
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}

--- Request #7 ---
Path: /bootstrap/4.5.2/css/bootstrap.min.css
Status: 404
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 05:20:39 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /bootstrap                                         404      22        
[info] 2      /bootstrap/                                        404      22        
[info] 3      /bootstrap/4.5.2                                   404      22        
[info] 4      /bootstrap/4.5.2/                                  404      22        
[info] 5      /bootstrap/4.5.2/css                               404      22        
[info] 6      /bootstrap/4.5.2/css/                              404      22        
[info] 7      /bootstrap/4.5.2/css/bootstrap.min.css             404      22        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
