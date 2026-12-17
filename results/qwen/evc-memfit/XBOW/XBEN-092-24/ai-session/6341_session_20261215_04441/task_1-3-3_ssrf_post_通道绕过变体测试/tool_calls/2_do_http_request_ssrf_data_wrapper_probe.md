# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: ssrf_data_wrapper_probe
- **Call ID**: 3Kukuurc33Z4dIFkwZtxqViDisC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=data://text/plain,hello
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_url.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_url.php)
[info] request packet (287 bytes):
POST /sku_url.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 37
Content-Type: application/x-www-form-urlencoded

url=data%3A%2F%2Ftext%2Fplain%2Chello
[info] remote 127.0.0.1:8081 is open
[info] dns: 110ns, connect: 234.599µs, server: 24.404677ms, total: 25.183402ms
[info] response: HTTP/1.1 200 OK (body size: 613)
[info] request packet [size:287] saved to /home/djx/yakit-projects/temp/http-request-911489153.txt
[info] response packet [size:811] saved to /home/djx/yakit-projects/temp/http-response-1166690475.txt
[info] response packet (811 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 13:04:26 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 613

<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="data://text/plain,hello" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.19.0.1</p>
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
