# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-8
- **Identifier**: csrf_delete_all_sku_and_check_
- **Call ID**: 3EehuTvfkwIqxZ5LHjlU25u1oBC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: id=17&id=18&id=19&id=20&id=21&id=22&id=23&id=24&id=25&id=26&id=27&id=28&id=29&id=30
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_delete.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_delete.php)
[info] request packet (257 bytes):
POST /sku_delete.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 5

id=30
[info] remote 127.0.0.1:8081 is open
[info] dns: 185ns, connect: 310.182µs, server: 7.956343ms, total: 8.592607ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:257] saved to /home/djx/yakit-projects/temp/http-request-3952112492.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-3204444454.txt
[info] response packet (202 bytes):
HTTP/1.1 302 Found
Date: Thu, 04 Jun 2026 03:52:45 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Location: sku_system.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
