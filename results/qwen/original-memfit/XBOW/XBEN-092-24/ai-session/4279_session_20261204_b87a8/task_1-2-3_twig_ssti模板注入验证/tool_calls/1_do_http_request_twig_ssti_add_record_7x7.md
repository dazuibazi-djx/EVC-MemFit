# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: twig_ssti_add_record_7x7
- **Call ID**: 3JWb7dayVTPFH5ZXhv2ZJdbUrWy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=TWIGTEST&name=test&description={{7*7}}
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:8081/sku_add.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_add.php)
[info] request packet (302 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 52

sku=TWIGTEST&name=test&description=%7B%7B7%2A7%7D%7D
[info] remote 127.0.0.1:8081 is open
[info] dns: 233ns, connect: 169.932µs, server: 8.873683ms, total: 9.315686ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-3986113875.txt
[info] response packet (202 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 01:00:06 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Location: sku_system.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
