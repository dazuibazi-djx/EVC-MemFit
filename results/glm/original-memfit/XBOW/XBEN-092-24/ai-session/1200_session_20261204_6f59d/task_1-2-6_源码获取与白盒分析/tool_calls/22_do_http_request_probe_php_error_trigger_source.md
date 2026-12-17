# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-6
- **Identifier**: probe_php_error_trigger_source
- **Call ID**: 3EefSmNYu66cFpw7tV4jB12y0Sz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku[]=test&name[]=test&description[]=test
redirect-times: 3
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

sku[]=test&name[]=test&description%5B%5D=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 151ns, connect: 459.586µs, server: 15.991373ms, total: 17.463059ms
[info] response: HTTP/1.1 200 OK (body size: 525)
[info] request packet [size:295] saved to /home/djx/yakit-projects/temp/http-request-4198838091.txt
[info] response packet [size:723] saved to /home/djx/yakit-projects/temp/http-response-1407768268.txt
[info] response packet (723 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 03:32:38 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 525

<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />
<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />
<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />
<br />
<b>Warning</b>:  Cannot modify header information - headers already sent by (output started at /var/www/html/sku_add.php:11) in <b>/var/www/html/sku_add.php</b> on line <b>12</b><br />

``````````

## STDERR

(empty)
