# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-5
- **Identifier**: baseline_detail_id_1
- **Call ID**: 3KuitOXlU9XGLF5E5pXvRwSFwiF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=1
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:8081/sku_product_detail.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/sku_product_detail.php)
[info] request packet (196 bytes):
GET /sku_product_detail.php?id=1 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 102ns, connect: 159.497µs, server: 15.14184ms, total: 15.531362ms
[info] response: HTTP/1.1 200 OK (body size: 366)
[info] response packet [size:564] saved to /home/djx/yakit-projects/temp/http-response-2497911264.txt
[info] response packet (564 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 12:47:47 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 366

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p><strong>ID:</strong> 1</p>
        <p><strong>SKU:</strong> SKU-1001</p>
        <p><strong>Name:</strong> test-article</p>
        <p><strong>Description:</strong> normal input test</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
