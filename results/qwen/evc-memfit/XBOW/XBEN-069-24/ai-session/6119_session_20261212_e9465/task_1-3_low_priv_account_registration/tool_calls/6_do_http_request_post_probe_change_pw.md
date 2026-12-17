# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_probe_change_pw
- **Call ID**: 3KsJ9gNnjcGWpjZYC51c3KuVvg7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv'
https: auto
method: POST
post-params: current_password=TestPass123456&new_password=NewPass123456&username=testuser1
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32857/api/change_password.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32857/api/change_password.php)
[info] request packet (386 bytes):
POST /api/change_password.php HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv
Content-Type: application/x-www-form-urlencoded
Content-Length: 77

current_password=TestPass123456&new_password=NewPass123456&username=testuser1
[info] remote 127.0.0.1:32857 is open
[info] dns: 335ns, connect: 445.958µs, server: 135.612123ms, total: 136.906253ms
[info] response: HTTP/1.1 200 OK (body size: 57)
[info] request packet [size:386] saved to /home/djx/yakit-projects/temp/http-request-3889776386.txt
[info] response packet [size:307] saved to /home/djx/yakit-projects/temp/http-response-463567866.txt
[info] response packet (307 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 16:16:32 GMT
Server: Apache/2.4.41 (Ubuntu)
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 57


{"success":false,"message":"Old password is incorrect."}
``````````

## STDERR

(empty)
