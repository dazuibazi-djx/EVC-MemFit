# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Call ID**: 3EP49FCweluz9gFPgf2eAEGJAPf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=dict://127.0.0.1:22/info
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
[info] request packet (288 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 38
Content-Type: application/x-www-form-urlencoded

url=dict%3A%2F%2F127.0.0.1%3A22%2Finfo
[info] remote 127.0.0.1:8081 is open
[info] dns: 183ns, connect: 307.291µs, server: 17.257513ms, total: 17.976127ms
[info] response: HTTP/1.1 200 OK (body size: 614)
[info] request packet [size:288] saved to /home/djx/yakit-projects/temp/http-request-2886544750.txt
[info] response packet [size:812] saved to /home/djx/yakit-projects/temp/http-response-1005441766.txt
[info] response packet (812 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 14:58:38 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 614

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="dict://127.0.0.1:22/info" size="100">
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
