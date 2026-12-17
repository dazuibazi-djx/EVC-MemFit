# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: probe_sku_search_ssti_raw_pack
- **Call ID**: 3Eea7jJwJOooaKus4anE37nY9Gh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: search={{7*7}}
headers: 'Content-Type: application/x-www-form-urlencoded'
https: auto
method: POST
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
[info] request packet (267 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 14

search={{7*7}}
[info] remote 127.0.0.1:8081 is open
[info] dns: 110ns, connect: 201.756µs, server: 24.592497ms, total: 25.156464ms
[info] response: HTTP/1.1 200 OK (body size: 340)
[info] request packet [size:267] saved to /home/djx/yakit-projects/temp/http-request-1628718523.txt
[info] response packet [size:538] saved to /home/djx/yakit-projects/temp/http-response-1858032634.txt
[info] response packet (538 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 02:48:43 GMT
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
