# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-8
- **Identifier**: validation_cross_trf_sku
- **Call ID**: 3Kuma1DoVTUl8SFNSswcBXBZAPo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://127.0.0.1:4455/sku_validation?data=TRF123
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:8081/sku_url.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_url.php)
[info] request packet (316 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 66
Content-Type: application/x-www-form-urlencoded

url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_validation%3Fdata%3DTRF123
[info] remote 127.0.0.1:8081 is open
[info] dns: 229ns, connect: 205.432µs, server: 17.57627ms, total: 18.609346ms
[info] response: HTTP/1.1 200 OK (body size: 703)
[info] response packet [size:901] saved to /home/djx/yakit-projects/temp/http-response-480608875.txt
[info] response packet (901 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 13:18:06 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 703

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://127.0.0.1:4455/sku_validation?data=TRF123" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.19.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <div>
            {"status":"success","data":[{"sku":"VAL123","valid":false},{"sku":"VAL456","valid":true},{"sku":"VAL789","valid":false}]}
        </div>
    

</body>
</html>

``````````

## STDERR

(empty)
