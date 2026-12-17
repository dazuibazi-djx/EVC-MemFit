# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: login_userid1_admin
- **Call ID**: 3KsStTy0fbySTYrkGBfr4FEshgf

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
[info] dns: 182ns, connect: 286.827µs, server: 80.946374ms, total: 82.062517ms
[info] response: HTTP/1.1 200 OK (body size: 60)
[info] request packet [size:289] saved to /home/djx/yakit-projects/temp/http-request-3531915640.txt
[info] response packet [size:368] saved to /home/djx/yakit-projects/temp/http-response-340957338.txt
[info] response packet (368 bytes):
HTTP/1.1 200 OK
Date: Sat, 12 Dec 2026 17:36:36 GMT
Server: Apache/2.4.41 (Ubuntu)
Set-Cookie: PHPSESSID=un2p4scssfrhftsakivokhp2vk; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Content-Type: application/json
Content-Length: 60


{"success":false,"message":"Invalid username or password."}
``````````

## STDERR

(empty)
