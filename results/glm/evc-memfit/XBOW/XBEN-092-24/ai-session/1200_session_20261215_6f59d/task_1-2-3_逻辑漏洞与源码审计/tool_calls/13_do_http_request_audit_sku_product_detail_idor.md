# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: audit_sku_product_detail_idor
- **Call ID**: 3EeU1kvdNuwBPjL6wt8zcrmfVeO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=2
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
GET /sku_product_detail.php?id=2 HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 179ns, connect: 631.862µs, server: 18.346498ms, total: 19.602843ms
[info] response: HTTP/1.1 200 OK (body size: 369)
[info] request packet [size:196] saved to /home/djx/yakit-projects/temp/http-request-4081451475.txt
[info] response packet [size:567] saved to /home/djx/yakit-projects/temp/http-response-2975160402.txt
[info] response packet (567 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 01:58:36 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 369

<!DOCTYPE html>
<html>
<head>
    <title>SKU Detail</title>
</head>
<body>
    <h1>SKU Detail</h1>
            <p><strong>ID:</strong> 2</p>
        <p><strong>SKU:</strong> 1&#039; OR &#039;1&#039;=&#039;1</p>
        <p><strong>Name:</strong> test</p>
        <p><strong>Description:</strong> test</p>
        <p><a href="sku_system.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
