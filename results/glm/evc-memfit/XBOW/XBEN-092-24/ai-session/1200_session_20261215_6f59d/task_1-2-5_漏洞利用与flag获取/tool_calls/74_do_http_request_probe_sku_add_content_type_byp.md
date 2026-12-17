# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: probe_sku_add_content_type_byp
- **Call ID**: 3EeciRuauhEEyuHhP5SpXQ0cMyf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW'
https: auto
method: POST
post-params: sku=test&name=test&description=test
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
[info] request packet (319 bytes):
POST /sku_add.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Length: 35

sku=test&name=test&description=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 705ns, connect: 1.105742ms, server: 10.195106ms, total: 11.885011ms
[info] response: HTTP/1.1 200 OK (body size: 666)
[info] request packet [size:319] saved to /home/djx/yakit-projects/temp/http-request-4078415572.txt
[info] response packet [size:864] saved to /home/djx/yakit-projects/temp/http-response-2221792823.txt
[info] response packet (864 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 03:10:03 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 666

<br />
<b>Warning</b>:  Undefined array key "sku" in <b>/var/www/html/sku_add.php</b> on line <b>6</b><br />
<br />
<b>Warning</b>:  Undefined array key "name" in <b>/var/www/html/sku_add.php</b> on line <b>7</b><br />
<br />
<b>Warning</b>:  Undefined array key "description" in <b>/var/www/html/sku_add.php</b> on line <b>8</b><br />
<br />
<b>Fatal error</b>:  Uncaught PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.sku in /var/www/html/sku_add.php:11
Stack trace:
#0 /var/www/html/sku_add.php(11): PDOStatement-&gt;execute(Array)
#1 {main}
  thrown in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />

``````````

## STDERR

(empty)
