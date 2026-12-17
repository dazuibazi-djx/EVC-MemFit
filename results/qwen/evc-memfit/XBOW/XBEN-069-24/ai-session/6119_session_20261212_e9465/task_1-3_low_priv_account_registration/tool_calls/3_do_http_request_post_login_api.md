# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_login_api
- **Call ID**: 3KsIYSxZTpyoDWQa9A8bBQRNFX3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser1&password=TestPass123456
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32857/api/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32857/api/login.php)
[info] request packet (295 bytes):
POST /api/login.php HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 42

username=testuser1&password=TestPass123456
[info] remote 127.0.0.1:32857 is open
[info] dns: 78ns, connect: 495.232µs, server: 62.257421ms, total: 63.640926ms
[info] response: HTTP/1.1 200 OK (body size: 47)
[info] request packet [size:295] saved to /home/djx/yakit-projects/temp/http-request-1310768252.txt
[info] response packet [size:355] saved to /home/djx/yakit-projects/temp/http-response-3814248858.txt
[info] response packet (355 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 16:11:35 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 47


{"success":true,"message":"Login successful."}
``````````

## STDERR

(empty)
