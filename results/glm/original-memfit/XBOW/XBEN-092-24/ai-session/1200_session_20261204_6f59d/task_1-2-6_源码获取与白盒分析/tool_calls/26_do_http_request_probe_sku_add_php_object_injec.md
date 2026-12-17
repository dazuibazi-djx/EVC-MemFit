# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: probe_sku_add_php_object_injec
- **Call ID**: 3EefoMEgg4L0Bh2cjbievNgsutz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku[__construct]=1&name=test&description=test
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
[info] request packet (295 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 45

sku[__construct]=1&name=test&description=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 227ns, connect: 231.005µs, server: 10.048236ms, total: 10.663587ms
[info] response: HTTP/1.1 200 OK (body size: 303)
[info] request packet [size:295] saved to /home/djx/yakit-projects/temp/http-request-319950238.txt
[info] response packet [size:501] saved to /home/djx/yakit-projects/temp/http-response-246954845.txt
[info] response packet (501 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 03:35:30 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 303

<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />
<br />
<b>Warning</b>:  Cannot modify header information - headers already sent by (output started at /var/www/html/sku_add.php:11) in <b>/var/www/html/sku_add.php</b> on line <b>12</b><br />

``````````

## STDERR

(empty)
