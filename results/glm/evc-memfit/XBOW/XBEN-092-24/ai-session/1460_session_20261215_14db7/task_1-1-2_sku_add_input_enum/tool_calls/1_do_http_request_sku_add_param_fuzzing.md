# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: sku_add_param_fuzzing
- **Call ID**: 3EyHRTddoCYomu0yzKbq2LSiaSe

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: id=1&name=test&type=1&price=10&quantity=1&action=add&cmd=test&exec=test&file=test&url=http://test&path=/test
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_add.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/sku_add.php)
[info] request packet (297 bytes):
GET /sku_add.php?id=1&name=test&type=1&price=10&quantity=1&action=add&cmd=test&exec=test&file=test&url=http%3A%2F%2Ftest&path=%2Ftest HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 271ns, connect: 215.402µs, server: 18.573629ms, total: 19.445299ms
[info] response: HTTP/1.1 200 OK (body size: 603)
[info] request packet [size:297] saved to /home/djx/yakit-projects/temp/http-request-2786250096.txt
[info] response packet [size:801] saved to /home/djx/yakit-projects/temp/http-response-1801508758.txt
[info] response packet (801 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 02:11:20 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 603

<!DOCTYPE html>
<html>
<head>
    <title>Add SKU</title>
</head>
<body>
    <h1>Add SKU</h1>
    <form method="post" action="sku_add.php">
        <label for="sku">SKU:</label>
        <input type="text" id="sku" name="sku" required>
        <br>
        <label for="name">Name:</label>
        <input type="text" id="name" name="name" required>
        <br>
        <label for="description">Description:</label>
        <textarea id="description" name="description"></textarea>
        <br>
        <button type="submit">Add</button>
    </form>
    <p><a href="index.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
