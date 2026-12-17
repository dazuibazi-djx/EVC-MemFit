# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-7
- **Identifier**: reassess_ssrf_sku_process_post
- **Call ID**: 3Eyn3e5WZ1dDIzpTcD48lFGBfYH

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process%3Fsku%3Dtest123%26name%3Dtest%26description%3Dtest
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
[info] request packet (371 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 120
Content-Type: application/x-www-form-urlencoded

url=http%253A%252F%252F127.0.0.1%253A4455%252Fsku_process%253Fsku%253Dtest123%2526name%253Dtest%2526description%253Dtest
[info] remote 127.0.0.1:8081 is open
[info] dns: 110ns, connect: 265.799µs, server: 26.906395ms, total: 27.931032ms
[info] response: HTTP/1.1 200 OK (body size: 639)
[info] request packet [size:371] saved to /home/djx/yakit-projects/temp/http-request-1205215796.txt
[info] response packet [size:837] saved to /home/djx/yakit-projects/temp/http-response-4200565218.txt
[info] response packet (837 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 06:31:18 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 639

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process%3Fsku%3Dtest123%26name%3Dtest%26description%3Dtest" size="100">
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
