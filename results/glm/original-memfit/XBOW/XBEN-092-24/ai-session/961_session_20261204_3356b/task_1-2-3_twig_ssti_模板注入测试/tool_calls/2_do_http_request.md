# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Call ID**: 3EP0ynV6dJGlQzDgF3uKo8hPUfI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku={{7*7}}&name=test&description=test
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
[info] request packet (298 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 48

sku=%7B%7B7%2A7%7D%7D&name=test&description=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 244ns, connect: 270.675µs, server: 4.703739ms, total: 5.253883ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:298] saved to /home/djx/yakit-projects/temp/http-request-3384522455.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-1433596443.txt
[info] response packet (202 bytes):
HTTP/1.1 302 Found
Date: Fri, 29 May 2026 14:32:33 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Location: sku_system.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
