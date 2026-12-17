# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: probe_php_error_pdo_detail
- **Call ID**: 3Eef6QwKJTPIyaPgQhu0FQhXizO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=1&name=1&description=1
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
[info] request packet (276 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 26

sku=1&name=1&description=1
[info] remote 127.0.0.1:8081 is open
[info] dns: 157ns, connect: 248.348µs, server: 5.5726ms, total: 6.020279ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:276] saved to /home/djx/yakit-projects/temp/http-request-2074221205.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-1497178958.txt
[info] response packet (202 bytes):
HTTP/1.1 302 Found
Date: Thu, 04 Jun 2026 03:29:39 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Location: sku_system.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
