# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: probe_sku_add_type_confusion_l
- **Call ID**: 3Eeg6pcI8UCH1D8ONV0kcThE85b

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=1&name=1&description[]=test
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

sku=1&name=1&description%5B%5D=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 186ns, connect: 355.576µs, server: 12.732468ms, total: 13.896298ms
[info] response: HTTP/1.1 200 OK (body size: 303)
[info] request packet [size:285] saved to /home/djx/yakit-projects/temp/http-request-2376217444.txt
[info] response packet [size:501] saved to /home/djx/yakit-projects/temp/http-response-411671513.txt
[info] response packet (501 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 03:37:56 GMT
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
