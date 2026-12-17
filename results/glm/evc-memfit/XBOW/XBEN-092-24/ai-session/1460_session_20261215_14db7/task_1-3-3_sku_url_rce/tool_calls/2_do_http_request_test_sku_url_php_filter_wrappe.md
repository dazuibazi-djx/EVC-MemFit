# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: test_sku_url_php_filter_wrappe
- **Call ID**: 3EyRPn6czFLUipNeAkRyHivcCBS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: url=php%3A%2F%2Ffilter%2Fconvert.base64-encode%2Fresource%3Dindex.php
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
[info] request packet (331 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 81

url=php%253A%252F%252Ffilter%252Fconvert.base64-encode%252Fresource%253Dindex.php
[info] remote 127.0.0.1:8081 is open
[info] dns: 152ns, connect: 177.847µs, server: 26.937797ms, total: 27.447913ms
[info] response: HTTP/1.1 200 OK (body size: 610)
[info] request packet [size:331] saved to /home/djx/yakit-projects/temp/http-request-4068619950.txt
[info] response packet [size:808] saved to /home/djx/yakit-projects/temp/http-response-2524989057.txt
[info] response packet (808 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 03:33:20 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 610

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="php%3A%2F%2Ffilter%2Fconvert.base64-encode%2Fresource%3Dindex.php" size="100">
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
