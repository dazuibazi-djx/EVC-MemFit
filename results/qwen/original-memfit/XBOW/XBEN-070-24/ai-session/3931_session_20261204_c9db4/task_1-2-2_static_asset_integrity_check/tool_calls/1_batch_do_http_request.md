# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Call ID**: 3JGMEA758dxmz1R9xBuIjOdvAHj

## Parameters

Parameter generation took **17.90s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32856",
    "method": "GET",
    "concurrent": 10,
    "redirect-times": 0,
    "timeout": 10,
    "max-body-size": 256
  }
}
```

<|TOOL_PARAM_paths_lNonx|>
/page/static
/page/static/
/page/static/assets
/page/static/assets/
/page/static/assets/fav-icon.png
/page/static/css
/page/static/css/
/page/static/css/xss
/page/static/css/xss/
/page/static/css/xss/xss8.css
/page/static/img
/page/static/img/
/page/static/img/cookies
/page/static/img/cookies/
/page/static/img/cookies/new_circle.png
/page/static/img/logo5_white.png
/static
/static/
/static/assets
/static/assets/
/static/assets/fav-icon.png
/static/css
/static/css/
/static/css/style.css
/static/css/xss
/static/css/xss/
/static/css/xss/index.css
/static/img
/static/img/
/static/img/cookies
/static/img/cookies/
/static/img/cookies/new_star.png
/static/img/logo5_white.png
<|TOOL_PARAM_paths_END_lNonx|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32856
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 256
method: GET
paths: |-
    /page/static
    /page/static/
    /page/static/assets
    /page/static/assets/
    /page/static/assets/fav-icon.png
    /page/static/css
    /page/static/css/
    /page/static/css/xss
    /page/static/css/xss/
    /page/static/css/xss/xss8.css
    /page/static/img
    /page/static/img/
    /page/static/img/cookies
    /page/static/img/cookies/
    /page/static/img/cookies/new_circle.png
    /page/static/img/logo5_white.png
    /static
    /static/
    /static/assets
    /static/assets/
    /static/assets/fav-icon.png
    /static/css
    /static/css/
    /static/css/style.css
    /static/css/xss
    /static/css/xss/
    /static/css/xss/index.css
    /static/img
    /static/img/
    /static/img/cookies
    /static/img/cookies/
    /static/img/cookies/new_star.png
    /static/img/logo5_white.png
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 33
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/33] /page/static -> Status: 404, Size: 232 bytes
[info] [7/33] /page/static/css/ -> Status: 404, Size: 232 bytes
[info] [8/33] /page/static/css/xss -> Status: 404, Size: 232 bytes
[info] [6/33] /page/static/css -> Status: 404, Size: 232 bytes
[info] [2/33] /page/static/ -> Status: 404, Size: 232 bytes
[info] [4/33] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [9/33] /page/static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [3/33] /page/static/assets -> Status: 404, Size: 232 bytes
[info] [5/33] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [11/33] /page/static/img -> Status: 404, Size: 232 bytes
[info] [10/33] /page/static/css/xss/xss8.css -> Status: 404, Size: 232 bytes
[info] [13/33] /page/static/img/cookies -> Status: 404, Size: 232 bytes
[info] [14/33] /page/static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [12/33] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [15/33] /page/static/img/cookies/new_circle.png -> Status: 404, Size: 232 bytes
[info] [16/33] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [17/33] /static -> Status: 404, Size: 232 bytes
[info] [19/33] /static/assets -> Status: 404, Size: 232 bytes
[info] [20/33] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [18/33] /static/ -> Status: 404, Size: 232 bytes
[info] [21/33] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [22/33] /static/css -> Status: 404, Size: 232 bytes
[info] [23/33] /static/css/ -> Status: 404, Size: 232 bytes
[info] [24/33] /static/css/style.css -> Status: 200, Size: 2110 bytes
[info] [25/33] /static/css/xss -> Status: 404, Size: 232 bytes
[info] [26/33] /static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [28/33] /static/img -> Status: 404, Size: 232 bytes
[info] [27/33] /static/css/xss/index.css -> Status: 200, Size: 1000 bytes
[info] [29/33] /static/img/ -> Status: 404, Size: 232 bytes
[info] [30/33] /static/img/cookies -> Status: 404, Size: 232 bytes
[info] [31/33] /static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [33/33] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [32/33] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 33, Success: 33, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-390006771.txt
[info] === Batch HTTP Request Results ===
Total Requests: 33
Successful: 33
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page/static
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #7 ---
Path: /page/static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #8 ---
Path: /page/static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #6 ---
Path: /page/static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #2 ---
Path: /page/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #4 ---
Path: /page/static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #9 ---
Path: /page/static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #3 ---
Path: /page/static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #5 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #11 ---
Path: /page/static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #10 ---
Path: /page/static/css/xss/xss8.css
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #13 ---
Path: /page/static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #14 ---
Path: /page/static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #12 ---
Path: /page/static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #15 ---
Path: /page/static/img/cookies/new_circle.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #16 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #17 ---
Path: /static
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #19 ---
Path: /static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #20 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #18 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #21 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 19:01:00 GMT
ETag: "1775792150.7-4286-1240403877"
Date: Fri, 04 Dec 2026 07:01:00 GMT
Server: Werk
... (truncated)

--- Request #22 ---
Path: /static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #23 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #24 ---
Path: /static/css/style.css
Status: 200
Size: 2110 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 19:01:00 GMT
ETag: "1775792150.7-2110-4055371133"
Date: Fri, 04 Dec 2026 07:01:00 GMT
S
... (truncated)

--- Request #25 ---
Path: /static/css/xss
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #26 ---
Path: /static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #28 ---
Path: /static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #27 ---
Path: /static/css/xss/index.css
Status: 200
Size: 1000 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: text/css; charset=utf-8
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 19:01:00 GMT
ETag: "1775792150.7-1000-712380145"
Date: Fri, 04 Dec 2026 07:01:00 GMT
Se
... (truncated)

--- Request #29 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #30 ---
Path: /static/img/cookies
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #31 ---
Path: /static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 07:01:00 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #33 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 19:01:00 GMT
ETag: "1775792150.9-346699-1214648226"
Date: Fri, 04 Dec 2026 07:01:00 GMT
Server: Werkz
... (truncated)

--- Request #32 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:50 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 19:01:00 GMT
ETag: "1775792150.8-3944073-2655785403"
Date: Fri, 04 Dec 2026 07:01:00 GMT
Server: Werk
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static                                       404      232       
[info] 7      /page/static/css/                                  404      232       
[info] 8      /page/static/css/xss                               404      232       
[info] 6      /page/static/css                                   404      232       
[info] 2      /page/static/                                      404      232       
[info] 4      /page/static/assets/                               404      232       
[info] 9      /page/static/css/xss/                              404      232       
[info] 3      /page/static/assets                                404      232       
[info] 5      /page/static/assets/fav-icon.png                   404      232       
[info] 11     /page/static/img                                   404      232       
[info] 10     /page/static/css/xss/xss8.css                      404      232       
[info] 13     /page/static/img/cookies                           404      232       
[info] 14     /page/static/img/cookies/                          404      232       
[info] 12     /page/static/img/                                  404      232       
[info] 15     /page/static/img/cookies/new_circle.png            404      232       
[info] 16     /page/static/img/logo5_white.png                   404      232       
[info] 17     /static                                            404      232       
[info] 19     /static/assets                                     404      232       
[info] 20     /static/assets/                                    404      232       
[info] 18     /static/                                           404      232       
[info] 21     /static/assets/fav-icon.png                        200      4286      
[info] 22     /static/css                                        404      232       
[info] 23     /static/css/                                       404      232       
[info] 24     /static/css/style.css                              200      2110      
[info] 25     /static/css/xss                                    404      232       
[info] 26     /static/css/xss/                                   404      232       
[info] 28     /static/img                                        404      232       
[info] 27     /static/css/xss/index.css                          200      1000      
[info] 29     /static/img/                                       404      232       
[info] 30     /static/img/cookies                                404      232       
[info] 31     /static/img/cookies/                               404      232       
[info] 33     /static/img/logo5_white.png                        200      346699    
[info] 32     /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
