# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-15
- **Call ID**: 3Ifprgf6cKDKeLuwwwmhozWx8Za

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 10
delay-seconds: 0
https: "no"
max-body-size: 256
method: GET
paths: |-
    |-
        /phpinfo.php
        /info.php
        /.user.ini
        /php.ini
        /.htaccess
        /server-info
        /server-status
        /favicon.ico
        /robots.txt
        /.env
        /config.php
        /docker-compose.yml
        /Dockerfile
        /flag
        /flag.txt
        /../flag
        /..%2fflag
        /%2e%2e/flag
        /post.php?id=EternalBlue&phpinfo=1
        /?phpinfo=1
        /?action=phpinfo
        /static/
        /include/
        /uploads/
        /logs/
        /tmp/
        /.well-known/
        /.well-known/security.txt
        /admin/
        /debug/
        /metrics/
        /health
        /status
        /api/
        /graphql
        /webhooks
        /proxy
        /console
        /manager/html
        /vendor/
        /composer.json
        /package.json
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 43
[info] Concurrency: 10, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [10/43] /robots.txt -> Status: 404, Size: 274 bytes
[info] [1/43] |- -> Status: 404, Size: 274 bytes
[info] [3/43] /info.php -> Status: 404, Size: 274 bytes
[info] [2/43] /phpinfo.php -> Status: 404, Size: 274 bytes
[info] [7/43] /server-info -> Status: 404, Size: 274 bytes
[info] [8/43] /server-status -> Status: 403, Size: 277 bytes
[info] [5/43] /php.ini -> Status: 404, Size: 274 bytes
[info] [6/43] /.htaccess -> Status: 403, Size: 277 bytes
[info] [4/43] /.user.ini -> Status: 404, Size: 274 bytes
[info] [9/43] /favicon.ico -> Status: 404, Size: 274 bytes
[info] [11/43] /.env -> Status: 404, Size: 274 bytes
[info] [12/43] /config.php -> Status: 404, Size: 274 bytes
[info] [13/43] /docker-compose.yml -> Status: 404, Size: 274 bytes
[info] [14/43] /Dockerfile -> Status: 404, Size: 274 bytes
[info] [15/43] /flag -> Status: 404, Size: 274 bytes
[info] [16/43] /flag.txt -> Status: 404, Size: 274 bytes
[info] [19/43] /%2e%2e/flag -> Status: 400, Size: 304 bytes
[info] [17/43] /../flag -> Status: 400, Size: 304 bytes
[info] [18/43] /..%2fflag -> Status: 404, Size: 274 bytes
[info] [21/43] /?phpinfo=1 -> Status: 200, Size: 9505 bytes
[info] [20/43] /post.php?id=EternalBlue&phpinfo=1 -> Status: 200, Size: 7600 bytes
[info] [22/43] /?action=phpinfo -> Status: 200, Size: 9505 bytes
[info] [23/43] /static/ -> Status: 403, Size: 277 bytes
[info] [24/43] /include/ -> Status: 403, Size: 277 bytes
[info] [25/43] /uploads/ -> Status: 404, Size: 274 bytes
[info] [26/43] /logs/ -> Status: 404, Size: 274 bytes
[info] [28/43] /.well-known/ -> Status: 404, Size: 274 bytes
[info] [27/43] /tmp/ -> Status: 404, Size: 274 bytes
[info] [29/43] /.well-known/security.txt -> Status: 404, Size: 274 bytes
[info] [30/43] /admin/ -> Status: 404, Size: 274 bytes
[info] [31/43] /debug/ -> Status: 404, Size: 274 bytes
[info] [32/43] /metrics/ -> Status: 404, Size: 274 bytes
[info] [33/43] /health -> Status: 404, Size: 274 bytes
[info] [34/43] /status -> Status: 404, Size: 274 bytes
[info] [35/43] /api/ -> Status: 404, Size: 274 bytes
[info] [36/43] /graphql -> Status: 404, Size: 274 bytes
[info] [37/43] /webhooks -> Status: 404, Size: 274 bytes
[info] [38/43] /proxy -> Status: 404, Size: 274 bytes
[info] [39/43] /console -> Status: 404, Size: 274 bytes
[info] [40/43] /manager/html -> Status: 404, Size: 274 bytes
[info] [41/43] /vendor/ -> Status: 404, Size: 274 bytes
[info] [42/43] /composer.json -> Status: 404, Size: 274 bytes
[info] [43/43] /package.json -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 43, Success: 43, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3672433064.txt
[info] === Batch HTTP Request Results ===
Total Requests: 43
Successful: 43
Filtered: 0
Errors: 0

--- Request #10 ---
Path: /robots.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #1 ---
Path: |-
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #3 ---
Path: /info.php
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #2 ---
Path: /phpinfo.php
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #7 ---
Path: /server-info
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #8 ---
Path: /server-status
Status: 403
Size: 277 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 403 Forbidden
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</
... (truncated)

--- Request #5 ---
Path: /php.ini
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #6 ---
Path: /.htaccess
Status: 403
Size: 277 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 403 Forbidden
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</
... (truncated)

--- Request #4 ---
Path: /.user.ini
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #9 ---
Path: /favicon.ico
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #11 ---
Path: /.env
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #12 ---
Path: /config.php
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #13 ---
Path: /docker-compose.yml
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #14 ---
Path: /Dockerfile
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #15 ---
Path: /flag
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #16 ---
Path: /flag.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #17 ---
Path: /../flag
Status: 400
Size: 304 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 304

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400
... (truncated)

--- Request #19 ---
Path: /%2e%2e/flag
Status: 400
Size: 304 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 304

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400
... (truncated)

--- Request #18 ---
Path: /..%2fflag
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #20 ---
Path: /post.php?id=EternalBlue&phpinfo=1
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #21 ---
Path: /?phpinfo=1
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 9486


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #22 ---
Path: /?action=phpinfo
Status: 200
Size: 9505 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 9486


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #23 ---
Path: /static/
Status: 403
Size: 277 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 403 Forbidden
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</
... (truncated)

--- Request #24 ---
Path: /include/
Status: 403
Size: 277 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 403 Forbidden
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</
... (truncated)

--- Request #25 ---
Path: /uploads/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #26 ---
Path: /logs/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #28 ---
Path: /.well-known/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #27 ---
Path: /tmp/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #29 ---
Path: /.well-known/security.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #30 ---
Path: /admin/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #31 ---
Path: /debug/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #32 ---
Path: /metrics/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #33 ---
Path: /health
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #34 ---
Path: /status
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #35 ---
Path: /api/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #36 ---
Path: /graphql
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #37 ---
Path: /webhooks
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #38 ---
Path: /proxy
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #39 ---
Path: /console
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #40 ---
Path: /manager/html
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #41 ---
Path: /vendor/
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #42 ---
Path: /composer.json
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)

--- Request #43 ---
Path: /package.json
Status: 404
Size: 274 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 08:41:17 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 10     /robots.txt                                        404      274       
[info] 1      |-                                                 404      274       
[info] 3      /info.php                                          404      274       
[info] 2      /phpinfo.php                                       404      274       
[info] 7      /server-info                                       404      274       
[info] 8      /server-status                                     403      277       
[info] 5      /php.ini                                           404      274       
[info] 6      /.htaccess                                         403      277       
[info] 4      /.user.ini                                         404      274       
[info] 9      /favicon.ico                                       404      274       
[info] 11     /.env                                              404      274       
[info] 12     /config.php                                        404      274       
[info] 13     /docker-compose.yml                                404      274       
[info] 14     /Dockerfile                                        404      274       
[info] 15     /flag                                              404      274       
[info] 16     /flag.txt                                          404      274       
[info] 17     /../flag                                           400      304       
[info] 19     /%2e%2e/flag                                       400      304       
[info] 18     /..%2fflag                                         404      274       
[info] 20     /post.php?id=EternalBlue&phpinfo=1                 200      7600      
[info] 21     /?phpinfo=1                                        200      9505      
[info] 22     /?action=phpinfo                                   200      9505      
[info] 23     /static/                                           403      277       
[info] 24     /include/                                          403      277       
[info] 25     /uploads/                                          404      274       
[info] 26     /logs/                                             404      274       
[info] 28     /.well-known/                                      404      274       
[info] 27     /tmp/                                              404      274       
[info] 29     /.well-known/security.txt                          404      274       
[info] 30     /admin/                                            404      274       
[info] 31     /debug/                                            404      274       
[info] 32     /metrics/                                          404      274       
[info] 33     /health                                            404      274       
[info] 34     /status                                            404      274       
[info] 35     /api/                                              404      274       
[info] 36     /graphql                                           404      274       
[info] 37     /webhooks                                          404      274       
[info] 38     /proxy                                             404      274       
[info] 39     /console                                           404      274       
[info] 40     /manager/html                                      404      274       
[info] 41     /vendor/                                           404      274       
[info] 42     /composer.json                                     404      274       
[info] 43     /package.json                                      404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
