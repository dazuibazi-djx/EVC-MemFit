# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: probe_sku_url_param_variants
- **Call ID**: 3EeY82KToXT9vohq6n3YxBgtyPP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: uri=http%3A%2F%2F127.0.0.1%3A4455%2Fsku_process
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
[info] request packet (307 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 57
Content-Type: application/x-www-form-urlencoded

uri=http%253A%252F%252F127.0.0.1%253A4455%252Fsku_process
[info] remote 127.0.0.1:8081 is open
[info] dns: 99ns, connect: 211.544µs, server: 27.18506ms, total: 28.137316ms
[info] response: HTTP/1.1 200 OK (body size: 453)
[info] request packet [size:307] saved to /home/djx/yakit-projects/temp/http-request-550825510.txt
[info] response packet [size:651] saved to /home/djx/yakit-projects/temp/http-response-1045462543.txt
[info] response packet (651 bytes):
HTTP/1.1 200 OK
Date: Thu, 04 Jun 2026 02:32:18 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 453

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
    

</body>
</html>

``````````

## STDERR

(empty)
