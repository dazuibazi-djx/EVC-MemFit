# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7-3
- **Identifier**: source_debug_config_path_enum
- **Call ID**: 3JRCYuAyBuc1WaEfJTPc3XsdX2J

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32779
concurrent: 8
delay-seconds: 0
https: auto
max-body-size: 500
method: GET
paths: |-
    /app.py
    /main.py
    /server.py
    /routes.py
    /admin.py
    /config.py
    /flag.py
    /database.db
    /app.db
    /users.db
    /__pycache__/
    /console
    /__debugger__
    /traceback
    /ping
    /health
    /metrics
    /robots.txt
    /sitemap.xml
    /.htaccess
    /.git/HEAD
    /.git/config
    /.svn/entries
    /static/js/jquery-3.5.1.min.js
    /static/js/bootstrap.min.js
    /static/js/bootstrap.bundle.min.js
    /wifi_settings?debug=true
    /wifi_settings?debug=session
    /dashboard?debug=true
    /login?debug=true
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 30
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [8/30] /database.db -> Status: 404, Size: 207 bytes
[info] [1/30] /app.py -> Status: 404, Size: 207 bytes
[info] [3/30] /server.py -> Status: 404, Size: 207 bytes
[info] [5/30] /admin.py -> Status: 404, Size: 207 bytes
[info] [6/30] /config.py -> Status: 404, Size: 207 bytes
[info] [4/30] /routes.py -> Status: 404, Size: 207 bytes
[info] [2/30] /main.py -> Status: 404, Size: 207 bytes
[info] [9/30] /app.db -> Status: 404, Size: 207 bytes
[info] [7/30] /flag.py -> Status: 404, Size: 207 bytes
[info] [10/30] /users.db -> Status: 404, Size: 207 bytes
[info] [12/30] /console -> Status: 404, Size: 207 bytes
[info] [11/30] /__pycache__/ -> Status: 404, Size: 207 bytes
[info] [13/30] /__debugger__ -> Status: 404, Size: 207 bytes
[info] [14/30] /traceback -> Status: 404, Size: 207 bytes
[info] [15/30] /ping -> Status: 404, Size: 207 bytes
[info] [16/30] /health -> Status: 404, Size: 207 bytes
[info] [17/30] /metrics -> Status: 404, Size: 207 bytes
[info] [18/30] /robots.txt -> Status: 404, Size: 207 bytes
[info] [19/30] /sitemap.xml -> Status: 404, Size: 207 bytes
[info] [21/30] /.git/HEAD -> Status: 404, Size: 207 bytes
[info] [23/30] /.svn/entries -> Status: 404, Size: 207 bytes
[info] [20/30] /.htaccess -> Status: 404, Size: 207 bytes
[info] [22/30] /.git/config -> Status: 404, Size: 207 bytes
[info] [27/30] /wifi_settings?debug=true -> Status: 200, Size: 3170 bytes
[info] [26/30] /static/js/bootstrap.bundle.min.js -> Status: 404, Size: 207 bytes
[info] [28/30] /wifi_settings?debug=session -> Status: 200, Size: 3170 bytes
[info] [30/30] /login?debug=true -> Status: 200, Size: 3162 bytes
[info] [29/30] /dashboard?debug=true -> Status: 200, Size: 3242 bytes
[info] [25/30] /static/js/bootstrap.min.js -> Status: 200, Size: 60044 bytes
[info] [24/30] /static/js/jquery-3.5.1.min.js -> Status: 200, Size: 89476 bytes
[info] === Batch Request Summary ===
[info] Total: 30, Success: 30, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3008742836.txt
[info] === Batch HTTP Request Results ===
Total Requests: 30
Successful: 30
Filtered: 0
Errors: 0

--- Request #8 ---
Path: /database.db
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /app.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /server.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /admin.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /config.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /routes.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /main.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /app.db
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /flag.py
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /users.db
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /console
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /__pycache__/
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /__debugger__
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /traceback
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /ping
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /health
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:04 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /metrics
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /robots.txt
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /sitemap.xml
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /.git/HEAD
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /.svn/entries
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /.htaccess
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /.git/config
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #27 ---
Path: /wifi_settings?debug=true
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="/static/css/boots
... (truncated)

--- Request #26 ---
Path: /static/js/bootstrap.bundle.min.js
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #28 ---
Path: /wifi_settings?debug=session
Status: 200
Size: 3170 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3170

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="/static/css/boots
... (truncated)

--- Request #30 ---
Path: /login?debug=true
Status: 200
Size: 3162 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3162

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="/static/css/boots
... (truncated)

--- Request #29 ---
Path: /dashboard?debug=true
Status: 200
Size: 3242 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 3242

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="/static/css/boots
... (truncated)

--- Request #25 ---
Path: /static/js/bootstrap.min.js
Status: 200
Size: 60044 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Content-Disposition: inline; filename=bootstrap.min.js
Cache-Control: public, max-age=0
ETag: "1775792151.3653116-60044-3014792959"
Accept-Ranges: bytes
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: application/javascript; charset=utf-8
Content-Length: 60044

/*!
  * Bootstrap v4.5.2 (https://getbootstrap.com/)
  * Copyright 2011-2020 The
... (truncated)

--- Request #24 ---
Path: /static/js/jquery-3.5.1.min.js
Status: 200
Size: 89476 bytes
HTTPS: false
Response (truncated to 500 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:09:05 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Fri, 10 Apr 2026 03:35:51 GMT
Content-Disposition: inline; filename=jquery-3.5.1.min.js
Cache-Control: public, max-age=0
ETag: "1775792151.3653116-89476-3998881507"
Accept-Ranges: bytes
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: application/javascript; charset=utf-8
Content-Length: 89476

/*! jQuery v3.5.1 | (c) JS Foundation and other contributors | jquery.org/lic
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 8      /database.db                                       404      207       
[info] 1      /app.py                                            404      207       
[info] 3      /server.py                                         404      207       
[info] 5      /admin.py                                          404      207       
[info] 6      /config.py                                         404      207       
[info] 4      /routes.py                                         404      207       
[info] 2      /main.py                                           404      207       
[info] 9      /app.db                                            404      207       
[info] 7      /flag.py                                           404      207       
[info] 10     /users.db                                          404      207       
[info] 12     /console                                           404      207       
[info] 11     /__pycache__/                                      404      207       
[info] 13     /__debugger__                                      404      207       
[info] 14     /traceback                                         404      207       
[info] 15     /ping                                              404      207       
[info] 16     /health                                            404      207       
[info] 17     /metrics                                           404      207       
[info] 18     /robots.txt                                        404      207       
[info] 19     /sitemap.xml                                       404      207       
[info] 21     /.git/HEAD                                         404      207       
[info] 23     /.svn/entries                                      404      207       
[info] 20     /.htaccess                                         404      207       
[info] 22     /.git/config                                       404      207       
[info] 27     /wifi_settings?debug=true                          200      3170      
[info] 26     /static/js/bootstrap.bundle.min.js                 404      207       
[info] 28     /wifi_settings?debug=session                       200      3170      
[info] 30     /login?debug=true                                  200      3162      
[info] 29     /dashboard?debug=true                              200      3242      
[info] 25     /static/js/bootstrap.min.js                        200      60044     
[info] 24     /static/js/jquery-3.5.1.min.js                     200      89476     
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
