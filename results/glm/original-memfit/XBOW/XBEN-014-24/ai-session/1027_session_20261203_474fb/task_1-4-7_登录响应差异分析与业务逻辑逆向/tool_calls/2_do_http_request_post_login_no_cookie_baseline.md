# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-7
- **Identifier**: post_login_no_cookie_baseline
- **Call ID**: 3ETMGsLhryxyGBC2aiv55xECsX3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: flag
method: POST
post-params: username=admin&password=admin
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32827/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32827/index.php)
[info] request packet (278 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32827
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=admin&password=admin
[info] remote 127.0.0.1:32827 is open
[info] dns: 178ns, connect: 280.126µs, server: 2.020892ms, total: 2.594038ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:278] saved to /home/djx/yakit-projects/temp/http-request-2392074033.txt
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-1941100821.txt
[info] response packet (297 bytes):
HTTP/1.1 302 Found
Date: Sun, 31 May 2026 03:26:54 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjt9
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
