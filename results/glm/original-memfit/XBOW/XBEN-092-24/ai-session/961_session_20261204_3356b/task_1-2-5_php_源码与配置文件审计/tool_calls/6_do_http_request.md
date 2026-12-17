# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Call ID**: 3EP2XykowPDZGGnBQtZ7FcBtrFC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: search[]=test
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_search.php)
[info] request packet (270 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 17
Content-Type: application/x-www-form-urlencoded

search%5B%5D=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 159ns, connect: 169.006µs, server: 17.861106ms, total: 18.367394ms
[info] response: HTTP/1.1 200 OK (body size: 568)
[info] request packet [size:270] saved to /home/djx/yakit-projects/temp/http-request-2171578655.txt
[info] response packet [size:766] saved to /home/djx/yakit-projects/temp/http-response-1533660106.txt
[info] response packet (766 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 14:45:27 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 568

<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_search.php</b> on line <b>10</b><br />
<br />
<b>Warning</b>:  Array to string conversion in <b>/var/www/html/sku_search.php</b> on line <b>10</b><br />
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
