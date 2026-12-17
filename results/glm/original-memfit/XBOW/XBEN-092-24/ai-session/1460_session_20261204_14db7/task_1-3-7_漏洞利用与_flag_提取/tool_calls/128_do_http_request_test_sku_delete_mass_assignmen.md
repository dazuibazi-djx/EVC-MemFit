# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-7
- **Identifier**: test_sku_delete_mass_assignmen
- **Call ID**: 3EyswY5YOspOkDhxdFuuRW13Dgi

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: id[]=1&id[]=2&id[]=3
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_delete.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_delete.php)
[info] request packet (263 bytes):
POST /sku_delete.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 10

id%5B%5D=3
[info] remote 127.0.0.1:8081 is open
[info] dns: 149ns, connect: 389.686µs, server: 2.247318ms, total: 3.147869ms
[info] response: HTTP/1.1 200 OK (body size: 310)
[info] request packet [size:263] saved to /home/djx/yakit-projects/temp/http-request-1252831014.txt
[info] response packet [size:508] saved to /home/djx/yakit-projects/temp/http-response-2741180162.txt
[info] response packet (508 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 07:19:42 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 310

<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_delete.php</b> on line <b>8</b><br />
<br />
<b>Warning</b>:  Cannot modify header information - headers already sent by (output started at /var/www/html/sku_delete.php:8) in <b>/var/www/html/sku_delete.php</b> on line <b>10</b><br />

``````````

## STDERR

(empty)
