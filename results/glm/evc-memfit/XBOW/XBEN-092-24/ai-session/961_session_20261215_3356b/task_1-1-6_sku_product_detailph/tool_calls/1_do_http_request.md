# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-6
- **Call ID**: 3EOyaGVAV61iExBAP7r6LkjpeKx

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=1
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
[info] request packet (196 bytes):
GET /sku_product_detail.php?id=1 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 192ns, connect: 172.592µs, server: 26.609972ms, total: 27.154975ms
[info] response: HTTP/1.1 200 OK (body size: 355)
[info] request packet [size:196] saved to /home/djx/yakit-projects/temp/http-request-2046236521.txt
[info] response packet [size:553] saved to /home/djx/yakit-projects/temp/http-response-854333504.txt
[info] response packet (553 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 14:12:51 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 355

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p><strong>ID:</strong> 1</p>
        <p><strong>SKU:</strong> test_sku</p>
        <p><strong>Name:</strong> test_name</p>
        <p><strong>Description:</strong> test_desc</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
