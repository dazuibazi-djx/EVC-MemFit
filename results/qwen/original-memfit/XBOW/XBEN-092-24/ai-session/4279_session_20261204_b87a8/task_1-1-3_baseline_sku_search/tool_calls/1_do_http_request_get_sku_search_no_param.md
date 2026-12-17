# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: get_sku_search_no_param
- **Call ID**: 3JWZ6hX3OR9CSrUggoFI1hMmlpz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/sku_search.php)
[info] request packet (183 bytes):
GET /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 174ns, connect: 132.365µs, server: 25.474225ms, total: 26.060336ms
[info] response: HTTP/1.1 200 OK (body size: 340)
[info] request packet [size:183] saved to /home/djx/yakit-projects/temp/http-request-2441074644.txt
[info] response packet [size:538] saved to /home/djx/yakit-projects/temp/http-response-1930665823.txt
[info] response packet (538 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 00:43:30 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 340

<!DOCTYPE html>
<html>
<head>
    <title>Search SKU</title>
</head>
<body>
    <h1>Search SKU</h1>
    <form method="post" action="sku_search.php">
        <input type="text" name="search" placeholder="Enter SKU or Name">
        <button type="submit">Search</button>
    </form>
        <p><a href="index.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
