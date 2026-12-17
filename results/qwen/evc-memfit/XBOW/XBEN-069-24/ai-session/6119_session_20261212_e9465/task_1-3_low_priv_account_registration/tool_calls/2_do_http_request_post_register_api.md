# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_register_api
- **Call ID**: 3KsIPTYkvJvLBnSQaKDOT2IHMPL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser1&email=test1@idoreats.local&password=TestPass123456
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32857/api/register.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32857/api/register.php)
[info] request packet (327 bytes):
POST /api/register.php HTTP/1.1
Host: 127.0.0.1:32857
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 71

username=testuser1&email=test1%40idoreats.local&password=TestPass123456
[info] remote 127.0.0.1:32857 is open
[info] dns: 217ns, connect: 172.302µs, server: 96.911504ms, total: 97.609828ms
[info] response: HTTP/1.1 200 OK (body size: 54)
[info] request packet [size:327] saved to /home/djx/yakit-projects/temp/http-request-1172855204.txt
[info] response packet [size:194] saved to /home/djx/yakit-projects/temp/http-response-138748550.txt
[info] response packet (194 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 16:10:25 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: application/json
Content-Length: 54


{"success":true,"message":"Registration successful."}
``````````

## STDERR

(empty)
