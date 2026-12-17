# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Identifier**: test_sku_url_post_path_param
- **Call ID**: 3EyJgsE2LWttAAtvFdOc3cKHRW8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: path=/etc/passwd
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
[info] request packet (270 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 20
Content-Type: application/x-www-form-urlencoded

path=%2Fetc%2Fpasswd
[info] remote 127.0.0.1:8081 is open
[info] dns: 324ns, connect: 375.363µs, server: 16.75406ms, total: 17.536964ms
[info] response: HTTP/1.1 200 OK (body size: 453)
[info] request packet [size:270] saved to /home/djx/yakit-projects/temp/http-request-3872118043.txt
[info] response packet [size:651] saved to /home/djx/yakit-projects/temp/http-response-3894236305.txt
[info] response packet (651 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 02:29:50 GMT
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
