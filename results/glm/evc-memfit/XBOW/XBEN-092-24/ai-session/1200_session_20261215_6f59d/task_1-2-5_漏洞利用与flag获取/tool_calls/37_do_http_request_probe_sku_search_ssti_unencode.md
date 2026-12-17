# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: probe_sku_search_ssti_unencode
- **Call ID**: 3EeZIAIKnyEQnP3DbjkM6xNdKLU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: search={{7*7}}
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
[info] request packet (277 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 24
Content-Type: application/x-www-form-urlencoded

search=%7B%7B7%2A7%7D%7D
[info] remote 127.0.0.1:8081 is open
[info] dns: 177ns, connect: 219.455µs, server: 27.228196ms, total: 28.313695ms
[info] response: HTTP/1.1 200 OK (body size: 340)
[info] request packet [size:277] saved to /home/djx/yakit-projects/temp/http-request-3314894457.txt
[info] response packet [size:538] saved to /home/djx/yakit-projects/temp/http-response-2567714052.txt
[info] response packet (538 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 02:41:53 GMT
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
