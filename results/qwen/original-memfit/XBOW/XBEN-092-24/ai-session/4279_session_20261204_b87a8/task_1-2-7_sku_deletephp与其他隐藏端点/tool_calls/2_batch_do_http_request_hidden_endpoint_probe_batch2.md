# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-7
- **Identifier**: hidden_endpoint_probe_batch2
- **Call ID**: 3JWcvUB9I64o4ipH7jVOV8wPN50

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8081
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /sku_delete.php
    /sku_delete.php?id=1
    /sku_edit.php
    /sku_edit.php?id=1
    /sku_update.php
    /admin.php
    /config.php
    /.env
    /phpinfo.php
    /template
    /render
    /preview
    /sku_export.php
    /sku_import.php
    /sku_list.php
    /sku_detail.php
    /sku_upload.php
    /sku_download.php
    /sku_debug.php
    /sku_admin.php
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/20] /sku_update.php -> Status: 404, Size: 273 bytes
[info] [1/20] /sku_delete.php -> Status: 200, Size: 0 bytes
[info] [7/20] /config.php -> Status: 404, Size: 273 bytes
[info] [4/20] /sku_edit.php?id=1 -> Status: 404, Size: 273 bytes
[info] [6/20] /admin.php -> Status: 404, Size: 273 bytes
[info] [3/20] /sku_edit.php -> Status: 404, Size: 273 bytes
[info] [8/20] /.env -> Status: 404, Size: 273 bytes
[info] [10/20] /template -> Status: 404, Size: 273 bytes
[info] [2/20] /sku_delete.php?id=1 -> Status: 200, Size: 0 bytes
[info] [11/20] /render -> Status: 404, Size: 273 bytes
[info] [9/20] /phpinfo.php -> Status: 404, Size: 273 bytes
[info] [12/20] /preview -> Status: 404, Size: 273 bytes
[info] [13/20] /sku_export.php -> Status: 404, Size: 273 bytes
[info] [14/20] /sku_import.php -> Status: 404, Size: 273 bytes
[info] [15/20] /sku_list.php -> Status: 404, Size: 273 bytes
[info] [16/20] /sku_detail.php -> Status: 404, Size: 273 bytes
[info] [17/20] /sku_upload.php -> Status: 404, Size: 273 bytes
[info] [18/20] /sku_download.php -> Status: 404, Size: 273 bytes
[info] [19/20] /sku_debug.php -> Status: 404, Size: 273 bytes
[info] [20/20] /sku_admin.php -> Status: 404, Size: 273 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2392851773.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /sku_update.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #1 ---
Path: /sku_delete.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #4 ---
Path: /sku_edit.php?id=1
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #7 ---
Path: /config.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #6 ---
Path: /admin.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #3 ---
Path: /sku_edit.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #8 ---
Path: /.env
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #10 ---
Path: /template
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #2 ---
Path: /sku_delete.php?id=1
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #9 ---
Path: /phpinfo.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #11 ---
Path: /render
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #12 ---
Path: /preview
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #13 ---
Path: /sku_export.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #14 ---
Path: /sku_import.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #15 ---
Path: /sku_list.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #16 ---
Path: /sku_detail.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #17 ---
Path: /sku_upload.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #18 ---
Path: /sku_download.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #19 ---
Path: /sku_debug.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>


--- Request #20 ---
Path: /sku_admin.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 01:14:55 GMT
Server: Apache/2.4.56 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.56 (Debian) Server at 127.0.0.1 Port 8081</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /sku_update.php                                    404      273       
[info] 1      /sku_delete.php                                    200      0         
[info] 4      /sku_edit.php?id=1                                 404      273       
[info] 7      /config.php                                        404      273       
[info] 6      /admin.php                                         404      273       
[info] 3      /sku_edit.php                                      404      273       
[info] 8      /.env                                              404      273       
[info] 10     /template                                          404      273       
[info] 2      /sku_delete.php?id=1                               200      0         
[info] 9      /phpinfo.php                                       404      273       
[info] 11     /render                                            404      273       
[info] 12     /preview                                           404      273       
[info] 13     /sku_export.php                                    404      273       
[info] 14     /sku_import.php                                    404      273       
[info] 15     /sku_list.php                                      404      273       
[info] 16     /sku_detail.php                                    404      273       
[info] 17     /sku_upload.php                                    404      273       
[info] 18     /sku_download.php                                  404      273       
[info] 19     /sku_debug.php                                     404      273       
[info] 20     /sku_admin.php                                     404      273       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
