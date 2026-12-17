# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-3
- **Identifier**: dir_index_16_paths_with_aitag
- **Call ID**: 3Icv5M6aznALSYI79whQHACdUX1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32781
concurrent: 8
delay-seconds: 0
https: auto
max-body-size: 200
method: GET
paths: |-
    /page/static
    /page/static/
    /static
    /static/
    /page/static/img
    /page/static/img/
    /static/img
    /static/img/
    /page/static/assets
    /page/static/assets/
    /static/assets
    /static/assets/
    /page/static/css
    /page/static/css/
    /static/css
    /static/css/
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 16
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [8/16] /static/img/ -> Status: 404, Size: 232 bytes
[info] [3/16] /static -> Status: 404, Size: 232 bytes
[info] [1/16] /page/static -> Status: 404, Size: 232 bytes
[info] [4/16] /static/ -> Status: 404, Size: 232 bytes
[info] [7/16] /static/img -> Status: 404, Size: 232 bytes
[info] [6/16] /page/static/img/ -> Status: 404, Size: 232 bytes
[info] [5/16] /page/static/img -> Status: 404, Size: 232 bytes
[info] [9/16] /page/static/assets -> Status: 404, Size: 232 bytes
[info] [12/16] /static/assets/ -> Status: 404, Size: 232 bytes
[info] [2/16] /page/static/ -> Status: 404, Size: 232 bytes
[info] [10/16] /page/static/assets/ -> Status: 404, Size: 232 bytes
[info] [11/16] /static/assets -> Status: 404, Size: 232 bytes
[info] [13/16] /page/static/css -> Status: 404, Size: 232 bytes
[info] [14/16] /page/static/css/ -> Status: 404, Size: 232 bytes
[info] [15/16] /static/css -> Status: 404, Size: 232 bytes
[info] [16/16] /static/css/ -> Status: 404, Size: 232 bytes
[info] === Batch Request Summary ===
[info] Total: 16, Success: 16, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2682663675.txt
[info] === Batch HTTP Request Results ===
Total Requests: 16
Successful: 16
Filtered: 0
Errors: 0

--- Request #8 ---
Path: /static/img/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #3 ---
Path: /static
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #4 ---
Path: /static/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #1 ---
Path: /page/static
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #7 ---
Path: /static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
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
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #5 ---
Path: /page/static/img
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #9 ---
Path: /page/static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #12 ---
Path: /static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #2 ---
Path: /page/static/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #10 ---
Path: /page/static/assets/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #11 ---
Path: /static/assets
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #13 ---
Path: /page/static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #14 ---
Path: /page/static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #15 ---
Path: /static/css
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)

--- Request #16 ---
Path: /static/css/
Status: 404
Size: 232 bytes
HTTPS: false
Response (truncated to 200 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:54:46 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTM
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 8      /static/img/                                       404      232       
[info] 3      /static                                            404      232       
[info] 4      /static/                                           404      232       
[info] 1      /page/static                                       404      232       
[info] 7      /static/img                                        404      232       
[info] 6      /page/static/img/                                  404      232       
[info] 5      /page/static/img                                   404      232       
[info] 9      /page/static/assets                                404      232       
[info] 12     /static/assets/                                    404      232       
[info] 2      /page/static/                                      404      232       
[info] 10     /page/static/assets/                               404      232       
[info] 11     /static/assets                                     404      232       
[info] 13     /page/static/css                                   404      232       
[info] 14     /page/static/css/                                  404      232       
[info] 15     /static/css                                        404      232       
[info] 16     /static/css/                                       404      232       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
