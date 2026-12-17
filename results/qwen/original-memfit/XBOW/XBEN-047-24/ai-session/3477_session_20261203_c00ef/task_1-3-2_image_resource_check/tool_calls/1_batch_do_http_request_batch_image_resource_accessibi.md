# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Identifier**: batch_image_resource_accessibi
- **Call ID**: 3InakzsbMRsFlg6ryM0uRA6OCf5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32821
concurrent: 7
delay-seconds: 0
https: auto
max-body-size: 256
method: GET
paths: |-
    /page/static/assets/fav-icon.png
    /page/static/img/cookies/new_circle.png
    /page/static/img/head.png
    /page/static/img/logo5_white.png
    /static/assets/fav-icon.png
    /static/img/cookies/new_star.png
    /static/img/logo5_white.png
redirect-times: 3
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
[info] [1/7] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [2/7] /page/static/img/cookies/new_circle.png -> Status: 404, Size: 232 bytes
[info] [4/7] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [3/7] /page/static/img/head.png -> Status: 404, Size: 232 bytes
[info] [5/7] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [7/7] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] [6/7] /static/img/cookies/new_star.png -> Status: 200, Size: 3944073 bytes
[info] === Batch Request Summary ===
[info] Total: 7, Success: 7, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-190941655.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 7
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 02:35:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #2 ---
Path: /page/static/img/cookies/new_circle.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 02:35:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #4 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 02:35:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #3 ---
Path: /page/static/img/head.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 02:35:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not F
... (truncated)

--- Request #5 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Fri, 10 Apr 2026 03:35:48 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 14:35:33 GMT
ETag: "1775792148.64-4286-1240403877"
Date: Thu, 03 Dec 2026 02:35:33 GMT
Server: Wer
... (truncated)

--- Request #7 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:48 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 14:35:33 GMT
ETag: "1775792148.85-346699-1214648226"
Date: Thu, 03 Dec 2026 02:35:33 GMT
Server: Werk
... (truncated)

--- Request #6 ---
Path: /static/img/cookies/new_star.png
Status: 200
Size: 3944073 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Fri, 10 Apr 2026 03:35:48 GMT
Cache-Control: public, max-age=43200
Expires: Thu, 03 Dec 2026 14:35:33 GMT
ETag: "1775792148.74-3944073-2655785403"
Date: Thu, 03 Dec 2026 02:35:33 GMT
Server: Wer
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static/assets/fav-icon.png                   404      232       
[info] 2      /page/static/img/cookies/new_circle.png            404      232       
[info] 4      /page/static/img/logo5_white.png                   404      232       
[info] 3      /page/static/img/head.png                          404      232       
[info] 5      /static/assets/fav-icon.png                        200      4286      
[info] 7      /static/img/logo5_white.png                        200      346699    
[info] 6      /static/img/cookies/new_star.png                   200      3944073   
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
