# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-5
- **Identifier**: post_sku_url_test_param
- **Call ID**: 3JWZUIVAaGs4AZL4GcLHfVFRJfu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://example.com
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
[info] request packet (278 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 28
Content-Type: application/x-www-form-urlencoded

url=http%3A%2F%2Fexample.com
[info] remote 127.0.0.1:8081 is open
[info] dns: 93ns, connect: 335.395µs, server: 18.538383ms, total: 19.272308ms
[info] response: HTTP/1.1 200 OK (body size: 608)
[info] request packet [size:278] saved to /home/djx/yakit-projects/temp/http-request-1041146891.txt
[info] response packet [size:806] saved to /home/djx/yakit-projects/temp/http-response-532699265.txt
[info] response packet (806 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 00:46:38 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 608

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://example.com" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.18.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <div>
            Invalid port. Only connections to port 4455 are allowed.
        </div>
    

</body>
</html>

``````````

## STDERR

(empty)
