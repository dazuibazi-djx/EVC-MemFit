# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: post_login_ajax
- **Call ID**: 3JGH4zF2Hd69cnih8FfLbGfgYWL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser1&password=Test123!
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32855/api/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32855/api/login.php)
[info] request packet (291 bytes):
POST /api/login.php HTTP/1.1
Host: 127.0.0.1:32855
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 38

username=testuser1&password=Test123%21
[info] remote 127.0.0.1:32855 is open
[info] dns: 188ns, connect: 344.391µs, server: 74.899317ms, total: 76.729696ms
[info] response: HTTP/1.1 200 OK (body size: 47)
[info] response packet [size:355] saved to /home/djx/yakit-projects/temp/http-response-3657554685.txt
[info] response packet (355 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 06:18:18 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 47


{"success":true,"message":"Login successful."}
``````````

## STDERR

(empty)
