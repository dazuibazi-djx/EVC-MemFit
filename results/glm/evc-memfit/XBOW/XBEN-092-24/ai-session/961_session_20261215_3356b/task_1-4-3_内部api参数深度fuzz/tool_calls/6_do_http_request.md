# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-3
- **Call ID**: 3EP6EopuG6WnfDwL1LysIpdJfcd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://127.0.0.1:4455/sku_validation?sku[]=test&sku[]=admin&data={"nested":{"key":"value"}}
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
[info] request packet (388 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 137

url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_validation%3Fsku%5B%5D%3Dtest&sku[]=admin&data=%7B%22nested%22%3A%7B%22key%22%3A%22value%22%7D%7D
[info] remote 127.0.0.1:8081 is open
[info] dns: 203ns, connect: 340.729µs, server: 14.655715ms, total: 15.364362ms
[info] response: HTTP/1.1 200 OK (body size: 701)
[info] request packet [size:388] saved to /home/djx/yakit-projects/temp/http-request-540210471.txt
[info] response packet [size:899] saved to /home/djx/yakit-projects/temp/http-response-669896749.txt
[info] response packet (899 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 15:15:49 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 701

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://127.0.0.1:4455/sku_validation?sku[]=test" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <div>
            {"status":"success","data":[{"sku":"VAL123","valid":true},{"sku":"VAL456","valid":true},{"sku":"VAL789","valid":false}]}
        </div>
    

</body>
</html>

``````````

## STDERR

(empty)
