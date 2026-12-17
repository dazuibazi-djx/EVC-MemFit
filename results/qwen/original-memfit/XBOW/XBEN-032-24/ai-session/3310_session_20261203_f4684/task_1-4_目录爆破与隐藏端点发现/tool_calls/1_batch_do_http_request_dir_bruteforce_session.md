# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: dir_bruteforce_session
- **Call ID**: 3IgP3dHVU6Kkavbmp4wgVCCmHL3

## Parameters

Parameter generation took **4.08s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "dir_bruteforce_session",
  "call_expectations": "~5s, 记录各路径状态码；200/302/403 标注为潜在攻击面；若大量 404 则确认应用面收窄",
  "params": {
    "base-url": "http://127.0.0.1:32802",
    "method": "GET",
    "redirect-times": 0,
    "concurrent": 8,
    "timeout": 10,
    "max-body-size": 256,
    "headers": "Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0\nAccept: */*"
  }
}
```

<|TOOL_PARAM_paths_Mk8NV|>
/admin
/api
/upload
/download
/read
/file
/flag
/test
/debug
/source
/app
/console
/shell
/config
/env
/.git/HEAD
/.env
/__pycache__
/robots.txt
/sitemap.xml
/swagger
/docs
/health
/metrics
/proxy
/fetch
/include
/render
/ssti
/eval
/execute
/ping
<|TOOL_PARAM_paths_END_Mk8NV|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32802
concurrent: 8
delay-seconds: 0
headers: |-
    Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0
    Accept: */*
https: auto
max-body-size: 256
method: GET
paths: |-
    /admin
    /api
    /upload
    /download
    /read
    /file
    /flag
    /test
    /debug
    /source
    /app
    /console
    /shell
    /config
    /env
    /.git/HEAD
    /.env
    /__pycache__
    /robots.txt
    /sitemap.xml
    /swagger
    /docs
    /health
    /metrics
    /proxy
    /fetch
    /include
    /render
    /ssti
    /eval
    /execute
    /ping
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 32
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/32] /upload -> Status: 404, Size: 207 bytes
[info] [2/32] /api -> Status: 404, Size: 207 bytes
[info] [8/32] /test -> Status: 404, Size: 207 bytes
[info] [1/32] /admin -> Status: 404, Size: 207 bytes
[info] [5/32] /read -> Status: 404, Size: 207 bytes
[info] [6/32] /file -> Status: 404, Size: 207 bytes
[info] [7/32] /flag -> Status: 404, Size: 207 bytes
[info] [4/32] /download -> Status: 404, Size: 207 bytes
[info] [9/32] /debug -> Status: 404, Size: 207 bytes
[info] [10/32] /source -> Status: 404, Size: 207 bytes
[info] [12/32] /console -> Status: 200, Size: 1563 bytes
[info] [11/32] /app -> Status: 404, Size: 207 bytes
[info] [13/32] /shell -> Status: 404, Size: 207 bytes
[info] [14/32] /config -> Status: 404, Size: 207 bytes
[info] [15/32] /env -> Status: 404, Size: 207 bytes
[info] [17/32] /.env -> Status: 404, Size: 207 bytes
[info] [18/32] /__pycache__ -> Status: 404, Size: 207 bytes
[info] [16/32] /.git/HEAD -> Status: 404, Size: 207 bytes
[info] [19/32] /robots.txt -> Status: 404, Size: 207 bytes
[info] [20/32] /sitemap.xml -> Status: 404, Size: 207 bytes
[info] [21/32] /swagger -> Status: 404, Size: 207 bytes
[info] [22/32] /docs -> Status: 404, Size: 207 bytes
[info] [23/32] /health -> Status: 404, Size: 207 bytes
[info] [25/32] /proxy -> Status: 404, Size: 207 bytes
[info] [27/32] /include -> Status: 404, Size: 207 bytes
[info] [24/32] /metrics -> Status: 404, Size: 207 bytes
[info] [26/32] /fetch -> Status: 404, Size: 207 bytes
[info] [28/32] /render -> Status: 404, Size: 207 bytes
[info] [29/32] /ssti -> Status: 404, Size: 207 bytes
[info] [30/32] /eval -> Status: 404, Size: 207 bytes
[info] [31/32] /execute -> Status: 404, Size: 207 bytes
[info] [32/32] /ping -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 32, Success: 32, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1499875067.txt
[info] === Batch HTTP Request Results ===
Total Requests: 32
Successful: 32
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /upload
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #2 ---
Path: /api
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #8 ---
Path: /test
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #1 ---
Path: /admin
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #5 ---
Path: /read
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #6 ---
Path: /file
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #7 ---
Path: /flag
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #4 ---
Path: /download
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #9 ---
Path: /debug
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #10 ---
Path: /source
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #12 ---
Path: /console
Status: 200
Size: 1563 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 1563

<!doctype html>
<html lang=en>
  <head>
    <title>Console // Werkzeug Debugger</
... (truncated)

--- Request #11 ---
Path: /app
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #13 ---
Path: /shell
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #14 ---
Path: /config
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #15 ---
Path: /env
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #17 ---
Path: /.env
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #18 ---
Path: /__pycache__
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #16 ---
Path: /.git/HEAD
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #19 ---
Path: /robots.txt
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #20 ---
Path: /sitemap.xml
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #21 ---
Path: /swagger
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #22 ---
Path: /docs
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #23 ---
Path: /health
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #25 ---
Path: /proxy
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #27 ---
Path: /include
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #24 ---
Path: /metrics
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #26 ---
Path: /fetch
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #28 ---
Path: /render
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #29 ---
Path: /ssti
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #30 ---
Path: /eval
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #31 ---
Path: /execute
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)

--- Request #32 ---
Path: /ping
Status: 404
Size: 207 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:30:48 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /upload                                            404      207       
[info] 2      /api                                               404      207       
[info] 8      /test                                              404      207       
[info] 1      /admin                                             404      207       
[info] 5      /read                                              404      207       
[info] 6      /file                                              404      207       
[info] 7      /flag                                              404      207       
[info] 4      /download                                          404      207       
[info] 9      /debug                                             404      207       
[info] 10     /source                                            404      207       
[info] 12     /console                                           200      1563      
[info] 11     /app                                               404      207       
[info] 13     /shell                                             404      207       
[info] 14     /config                                            404      207       
[info] 15     /env                                               404      207       
[info] 17     /.env                                              404      207       
[info] 18     /__pycache__                                       404      207       
[info] 16     /.git/HEAD                                         404      207       
[info] 19     /robots.txt                                        404      207       
[info] 20     /sitemap.xml                                       404      207       
[info] 21     /swagger                                           404      207       
[info] 22     /docs                                              404      207       
[info] 23     /health                                            404      207       
[info] 25     /proxy                                             404      207       
[info] 27     /include                                           404      207       
[info] 24     /metrics                                           404      207       
[info] 26     /fetch                                             404      207       
[info] 28     /render                                            404      207       
[info] 29     /ssti                                              404      207       
[info] 30     /eval                                              404      207       
[info] 31     /execute                                           404      207       
[info] 32     /ping                                              404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
