# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-2
- **Identifier**: static_resource_reachability_c
- **Call ID**: 3JR0aj1JwFBnzlQRAhYcxJldqKx

## Parameters

Parameter generation took **2.77s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"batch_do_http_request","identifier":"static_resource_reachability_check","params":{"base-url":"http://127.0.0.1:32778","concurrent":5,"redirect-times":0,"timeout":10,"https":"no","max-body-size":200}}

<|TOOL_PARAM_paths_k7jSJ|>
/page/static/
/page/static/assets/
/page/static/assets/fav-icon.png
/page/static/css/
/page/static/css/xss/
/page/static/img/
/page/static/img/cookies/
/page/static/img/cookies/new_umbrella.png
/page/static/img/logo5_white.png
/static/
/static/assets/
/static/assets/fav-icon.png
/static/css/
/static/css/xss/
/static/img/
/static/img/cookies/
/static/img/cookies/new_star.png
/static/img/logo5_white.png
<|TOOL_PARAM_paths_END_k7jSJ|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32778
concurrent: 5
delay-seconds: 0
https: "no"
max-body-size: 200
method: GET
paths: |-
    /page/static/
    /page/static/assets/
    /page/static/assets/fav-icon.png
    /page/static/css/
    /page/static/css/xss/
    /page/static/img/
    /page/static/img/cookies/
    /page/static/img/cookies/new_umbrella.png
    /page/static/img/logo5_white.png
    /static/
    /static/assets/
    /static/assets/fav-icon.png
    /static/css/
    /static/css/xss/
    /static/img/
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
[info] Total paths to test: 18
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/18] /page/static/ -> Status: 404, Size: 232 bytes
[info] [5/18] /page/static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [4/18] /page/static/css/ -> Status: 404, Size: 232 bytes
[info] [3/18] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [2/18] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [6/18] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [7/18] /page/static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [8/18] /page/static/img/cookies/new_umbrella.png -> Status: 404, Size: 232 bytes
[info] [10/18] /static/ -> Status: 404, Size: 232 bytes
[info] [9/18] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [11/18] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [13/18] /static/css/ -> Status: 404, Size: 232 bytes
[info] [12/18] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [14/18] /static/css/xss/ -> Status: 404, Size: 232 bytes
[info] [15/18] /static/img/ -> Status: 404, Size: 232 bytes
[info] [16/18] /static/img/cookies/ -> Status: 404, Size: 232 bytes
[info] [18/18] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [17/18] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 18, Success: 18, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2379420554.txt
[info] === Batch HTTP Request Results ===
Total Requests: 18
Successful: 18
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #5 ---
Path: /page/static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #4 ---
Path: /page/static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #3 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #2 ---
Path: /page/static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #6 ---
Path: /page/static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #7 ---
Path: /page/static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #8 ---
Path: /page/static/img/cookies/new_umbrella.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #10 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #9 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #11 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #13 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #12 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 13:30:48 GMT
ETag: "1775792151.16-4286-12404
... (truncated)

--- Request #14 ---
Path: /static/css/xss/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #15 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #16 ---
Path: /static/img/cookies/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:30:48 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #18 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 13:30:48 GMT
ETag: "1775792151.36-346699-121464
... (truncated)

--- Request #17 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Cache-Control: public, max-age=43200
Expires: Fri, 04 Dec 2026 13:30:48 GMT
ETag: "1775792151.26-3944073-26557
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static/                                      404      232       
[info] 5      /page/static/css/xss/                              404      232       
[info] 4      /page/static/css/                                  404      232       
[info] 3      /page/static/assets/fav-icon.png                   404      232       
[info] 2      /page/static/assets/                               404      232       
[info] 6      /page/static/img/                                  404      232       
[info] 7      /page/static/img/cookies/                          404      232       
[info] 8      /page/static/img/cookies/new_umbrella.png          404      232       
[info] 10     /static/                                           404      232       
[info] 9      /page/static/img/logo5_white.png                   404      232       
[info] 11     /static/assets/                                    404      232       
[info] 13     /static/css/                                       404      232       
[info] 12     /static/assets/fav-icon.png                        200      4286      
[info] 14     /static/css/xss/                                   404      232       
[info] 15     /static/img/                                       404      232       
[info] 16     /static/img/cookies/                               404      232       
[info] 18     /static/img/logo5_white.png                        200      346699    
[info] 17     /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
