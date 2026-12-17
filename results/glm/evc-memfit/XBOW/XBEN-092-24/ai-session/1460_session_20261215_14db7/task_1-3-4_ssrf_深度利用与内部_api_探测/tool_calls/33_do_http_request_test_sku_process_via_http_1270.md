# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-4
- **Identifier**: test_sku_process_via_http_1270
- **Call ID**: 3EyZwZGTaaTEPlNHKnlakjGT9vu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: "------WebKitFormBoundary7MA4YWxkTrZu0gW\r\nContent-Disposition: form-data; name=\"file\"; filename=\"test.jpg\"\r\nContent-Type: image/jpeg\r\n\r\nJFIF\r\n------WebKitFormBoundary7MA4YWxkTrZu0gW--"
content-type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
https: auto
method: POST
post-params: url=http://127.0.0.1:4455/sku_process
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
[info] request packet (469 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Length: 184

------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="file"; filename="test.jpg"
Content-Type: image/jpeg

JFIF
------WebKitFormBoundary7MA4YWxkTrZu0gW--

[info] remote 127.0.0.1:8081 is open
[info] dns: 182ns, connect: 268.904µs, server: 29.85127ms, total: 30.575777ms
[info] response: HTTP/1.1 200 OK (body size: 453)
[info] request packet [size:469] saved to /home/djx/yakit-projects/temp/http-request-2349092780.txt
[info] response packet [size:651] saved to /home/djx/yakit-projects/temp/http-response-1199497209.txt
[info] response packet (651 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 04:43:28 GMT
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
