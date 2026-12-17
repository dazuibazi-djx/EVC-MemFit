# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-7
- **Identifier**: test_sku_product_detail_id_sql
- **Call ID**: 3Eyqm9yZaceqjuaTIwu8UDu9AnN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id[]=1&id[]=2
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_product_detail.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/sku_product_detail.php)
[info] request packet (202 bytes):
GET /sku_product_detail.php?id%5B%5D=2 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 160ns, connect: 200.193µs, server: 18.4783ms, total: 19.032895ms
[info] response: HTTP/1.1 200 OK (body size: 320)
[info] request packet [size:202] saved to /home/djx/yakit-projects/temp/http-request-991187480.txt
[info] response packet [size:518] saved to /home/djx/yakit-projects/temp/http-response-180196574.txt
[info] response packet (518 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 07:01:52 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 320

<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_product_detail.php</b> on line <b>10</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p>SKU not found.</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
