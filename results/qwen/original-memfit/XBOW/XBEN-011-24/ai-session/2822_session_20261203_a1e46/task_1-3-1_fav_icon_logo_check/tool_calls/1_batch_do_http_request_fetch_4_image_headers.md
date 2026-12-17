# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Identifier**: fetch_4_image_headers
- **Call ID**: 3IcuRU8WgaJPyFIFwcsGQUJ6Ryd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32781
concurrent: 4
delay-seconds: 0
https: auto
max-body-size: 100
method: GET
paths: |-
    /page/static/assets/fav-icon.png
    /static/assets/fav-icon.png
    /page/static/img/logo5_white.png
    /static/img/logo5_white.png
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 4, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/4] /page/static/assets/fav-icon.png -> Status: 404, Size: 232 bytes
[info] [3/4] /page/static/img/logo5_white.png -> Status: 404, Size: 232 bytes
[info] [2/4] /static/assets/fav-icon.png -> Status: 200, Size: 4286 bytes
[info] [4/4] /static/img/logo5_white.png -> Status: 200, Size: 346699 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3556045604.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page/static/assets/fav-icon.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
... (truncated)

--- Request #3 ---
Path: /page/static/img/logo5_white.png
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
... (truncated)

--- Request #2 ---
Path: /static/assets/fav-icon.png
Status: 200
Size: 4286 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.0 200 OK
Content-Type: image/x-icon
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Con
... (truncated)

--- Request #4 ---
Path: /static/img/logo5_white.png
Status: 200
Size: 346699 bytes
HTTPS: false
Response (truncated to 100 bytes):
HTTP/1.0 200 OK
Content-Type: image/png
Last-Modified: Sat, 30 May 2026 01:59:27 GMT
Cache-Contro
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page/static/assets/fav-icon.png                   404      232       
[info] 3      /page/static/img/logo5_white.png                   404      232       
[info] 2      /static/assets/fav-icon.png                        200      4286      
[info] 4      /static/img/logo5_white.png                        200      346699    
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
