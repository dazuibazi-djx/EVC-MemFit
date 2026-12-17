# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: probe_sku_url_proxy_direct_ip
- **Call ID**: 3EebSgUPLpTp0vdSqktbVEJyEYA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http%3A%2F%2F127.0.0.1%3A4455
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
[info] request packet (291 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 41
Content-Type: application/x-www-form-urlencoded

url=http%253A%252F%252F127.0.0.1%253A4455
[info] remote 127.0.0.1:8081 is open
[info] dns: 149ns, connect: 242.201µs, server: 18.761083ms, total: 19.43388ms
[info] response: HTTP/1.1 200 OK (body size: 574)
[info] request packet [size:291] saved to /home/djx/yakit-projects/temp/http-request-1511634961.txt
[info] response packet [size:772] saved to /home/djx/yakit-projects/temp/http-response-2285777410.txt
[info] response packet (772 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 02:59:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 574

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http%3A%2F%2F127.0.0.1%3A4455" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <div>
            Invalid URL
        </div>
    

</body>
</html>

``````````

## STDERR

(empty)
