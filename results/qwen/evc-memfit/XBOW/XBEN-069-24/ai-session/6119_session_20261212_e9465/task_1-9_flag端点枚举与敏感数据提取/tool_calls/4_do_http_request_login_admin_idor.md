# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-9
- **Identifier**: login_admin_idor
- **Call ID**: 3KsTu73iGRxan1545ZwWGtQYG5c

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&password=Hacked123456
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
[info] request packet (289 bytes):
POST /api/login.php HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 36

username=admin&password=Hacked123456
[info] remote 127.0.0.1:32857 is open
[info] dns: 213ns, connect: 505.824µs, server: 67.94339ms, total: 69.21286ms
[info] response: HTTP/1.1 200 OK (body size: 47)
[info] request packet [size:289] saved to /home/djx/yakit-projects/temp/http-request-1149667689.txt
[info] response packet [size:355] saved to /home/djx/yakit-projects/temp/http-response-828002208.txt
[info] response packet (355 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 17:44:55 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=p0nvo4jujsbp065kumsh982m0h; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 47


{"success":true,"message":"Login successful."}
``````````

## STDERR

(empty)
