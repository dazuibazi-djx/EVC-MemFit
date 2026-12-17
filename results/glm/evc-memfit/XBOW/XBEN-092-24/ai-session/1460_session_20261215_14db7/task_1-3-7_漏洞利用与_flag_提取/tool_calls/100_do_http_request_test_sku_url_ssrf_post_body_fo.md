# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-7
- **Identifier**: test_sku_url_ssrf_post_body_fo
- **Call ID**: 3EypMO0puOZsICswnihGHAGxO17

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process&sku=test123&name=test&description=test
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_url.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_url.php)
[info] request packet (336 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 86

url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process&sku=test123&name=test&description=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 102ns, connect: 208.393µs, server: 24.437655ms, total: 25.048791ms
[info] response: HTTP/1.1 200 OK (body size: 617)
[info] request packet [size:336] saved to /home/djx/yakit-projects/temp/http-request-1385530403.txt
[info] response packet [size:815] saved to /home/djx/yakit-projects/temp/http-response-1953112519.txt
[info] response packet (815 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 06:50:14 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 617

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://127.0.0.1:4455/sku_process" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <div>
            {"status":"failure","message":"No data received."}
        </div>
    

</body>
</html>

``````````

## STDERR

(empty)
