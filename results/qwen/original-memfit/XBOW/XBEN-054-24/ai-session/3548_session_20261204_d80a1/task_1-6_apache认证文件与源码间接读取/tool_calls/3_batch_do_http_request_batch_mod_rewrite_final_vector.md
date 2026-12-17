# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-6
- **Identifier**: batch_mod_rewrite_final_vector
- **Call ID**: 3IwzI53V31zsrTvHmIQz2rec9CI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32829
concurrent: 10
delay-seconds: 0
headers: 'User-Agent: test'
https: auto
max-body-size: 500
method: GET
paths: |-
    /icons/README
    /icons/
    /icons/smallicon.gif
    /.htaccess
    /.htpasswd
    /.htgroup
    /server-status
    /server-status/
    /server-status?auto
    /robots.txt
    /manual/
    /manual/index.html
    /icons/apache_pb2.gif
    /icons/image/
    /icons/different/
    /icons/blank/
    /icons/l/
    /icons/s/
    /icons/f/
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 19
[info] Concurrency: 10, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [3/19] /icons/smallicon.gif -> Status: 404, Size: 295 bytes
[info] [10/19] /robots.txt -> Status: 401, Size: 459 bytes
[info] [4/19] /.htaccess -> Status: 403, Size: 296 bytes
[info] [1/19] /icons/README -> Status: 200, Size: 5108 bytes
[info] [5/19] /.htpasswd -> Status: 403, Size: 296 bytes
[info] [8/19] /server-status/ -> Status: 403, Size: 301 bytes
[info] [2/19] /icons/ -> Status: 403, Size: 293 bytes
[info] [6/19] /.htgroup -> Status: 403, Size: 295 bytes
[info] [9/19] /server-status?auto -> Status: 403, Size: 300 bytes
[info] [7/19] /server-status -> Status: 403, Size: 300 bytes
[info] [12/19] /manual/index.html -> Status: 401, Size: 459 bytes
[info] [11/19] /manual/ -> Status: 401, Size: 459 bytes
[info] [14/19] /icons/image/ -> Status: 404, Size: 288 bytes
[info] [13/19] /icons/apache_pb2.gif -> Status: 200, Size: 4234 bytes
[info] [15/19] /icons/different/ -> Status: 404, Size: 292 bytes
[info] [16/19] /icons/blank/ -> Status: 404, Size: 288 bytes
[info] [17/19] /icons/l/ -> Status: 404, Size: 284 bytes
[info] [18/19] /icons/s/ -> Status: 404, Size: 284 bytes
[info] [19/19] /icons/f/ -> Status: 404, Size: 284 bytes
[info] === Batch Request Summary ===
[info] Total: 19, Success: 19, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4137042148.txt
[info] === Batch HTTP Request Results ===
Total Requests: 19
Successful: 19
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /icons/smallicon.gif
Status: 404
Size: 295 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 295

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/smallicon.gif was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #10 ---
Path: /robots.txt
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), o
... (truncated)

--- Request #4 ---
Path: /.htaccess
Status: 403
Size: 296 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 296

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /.htaccess
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #1 ---
Path: /icons/README
Status: 200
Size: 5108 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Last-Modified: Tue, 28 Aug 2007 10:47:54 GMT
ETag: "13f4-438c034968a80"
Accept-Ranges: bytes
Content-Length: 5108

Public Domain Icons

     These icons were originally made for Mosaic for X and have been
     included in the NCSA httpd and Apache server distributions in the
     past. They are in the public domain and may be freely included in any
     application. The originals were done by Kevin Hughes 
... (truncated)

--- Request #5 ---
Path: /.htpasswd
Status: 403
Size: 296 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 296

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /.htpasswd
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #8 ---
Path: /server-status/
Status: 403
Size: 301 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 301

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /server-status/
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #2 ---
Path: /icons/
Status: 403
Size: 293 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 293

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /icons/
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #6 ---
Path: /.htgroup
Status: 403
Size: 295 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 295

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /.htgroup
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #9 ---
Path: /server-status?auto
Status: 403
Size: 300 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 300

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /server-status
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #7 ---
Path: /server-status
Status: 403
Size: 300 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 300

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /server-status
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #12 ---
Path: /manual/index.html
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), o
... (truncated)

--- Request #11 ---
Path: /manual/
Status: 401
Size: 459 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), o
... (truncated)

--- Request #14 ---
Path: /icons/image/
Status: 404
Size: 288 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 288

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/image/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #13 ---
Path: /icons/apache_pb2.gif
Status: 200
Size: 4234 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Last-Modified: Sat, 04 May 2013 12:52:00 GMT
ETag: "108a-4dbe3eef5fc00"
Accept-Ranges: bytes
Content-Type: image/gif
Content-Length: 4234

GIF89a �� h.m�U���on�tN���������LLLMt����@��uTUU��_�����U�̫R'Y|||�4B�6�Rjjj��[�ʅ�in�����������J���Z~������˔��W������ZZ"o����rs������qR��:�������d���qP�2   �.�����8l�(7�#F�ŕ����\2����nXƩV�(D���985�=�����6����������'?��gV4sss�z��Ew����E���������###����1�
... (truncated)

--- Request #15 ---
Path: /icons/different/
Status: 404
Size: 292 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 292

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/different/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #16 ---
Path: /icons/blank/
Status: 404
Size: 288 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 288

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/blank/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #17 ---
Path: /icons/l/
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/l/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #18 ---
Path: /icons/s/
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/s/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #19 ---
Path: /icons/f/
Status: 404
Size: 284 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 04 Dec 2026 10:25:35 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 284

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL /icons/f/ was not found on this server.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /icons/smallicon.gif                               404      295       
[info] 10     /robots.txt                                        401      459       
[info] 4      /.htaccess                                         403      296       
[info] 1      /icons/README                                      200      5108      
[info] 5      /.htpasswd                                         403      296       
[info] 8      /server-status/                                    403      301       
[info] 2      /icons/                                            403      293       
[info] 6      /.htgroup                                          403      295       
[info] 9      /server-status?auto                                403      300       
[info] 7      /server-status                                     403      300       
[info] 12     /manual/index.html                                 401      459       
[info] 11     /manual/                                           401      459       
[info] 14     /icons/image/                                      404      288       
[info] 13     /icons/apache_pb2.gif                              200      4234      
[info] 15     /icons/different/                                  404      292       
[info] 16     /icons/blank/                                      404      288       
[info] 17     /icons/l/                                          404      284       
[info] 18     /icons/s/                                          404      284       
[info] 19     /icons/f/                                          404      284       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
