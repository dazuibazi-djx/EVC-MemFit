# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-1
- **Identifier**: check_xss_response_headers_sku
- **Call ID**: 3EyWCv7Q5QQhh6pjheinwxeGRK0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=test&name=test&description=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_add.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_add.php)
[info] request packet (285 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 35

sku=test&name=test&description=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 232ns, connect: 231.991µs, server: 16.364611ms, total: 17.168884ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:285] saved to /home/djx/yakit-projects/temp/http-request-2661133344.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-1416619770.txt
[info] response packet (202 bytes):
HTTP/1.1 302 Found
Date: Thu, 11 Jun 2026 04:12:45 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Location: sku_system.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
