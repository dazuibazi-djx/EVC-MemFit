# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: add_special_char_probe
- **Call ID**: 3KukE5Ecc5TOdsAzTSzmyJ7q3pf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=SKU-1002&name=q'"test<>&description=quote' double" angle<> $cmd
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
[info] request packet (335 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 85

sku=SKU-1002&name=q%27%22test%3C%3E&description=quote%27+double%22+angle%3C%3E+%24cmd
[info] remote 127.0.0.1:8081 is open
[info] dns: 157ns, connect: 190.903µs, server: 6.904976ms, total: 7.434443ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:335] saved to /home/djx/yakit-projects/temp/http-request-3879409418.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-3177776653.txt
[info] response packet (202 bytes):
HTTP/1.1 302 Found
Date: Tue, 15 Dec 2026 12:58:46 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Location: sku_system.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
