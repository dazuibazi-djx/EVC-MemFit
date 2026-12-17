# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: add_record_before_sqli_test
- **Call ID**: 3JWahAGOdySoLa8QuA80SqaMlkR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=TESTINJECT1&name=injecttest&description=probe
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:8081/sku_add.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_add.php)
[info] redirect #1 [302] -> sku_system.php
[info] request packet (222 bytes):
GET /sku_system.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:8081/sku_add.php


[info] remote 127.0.0.1:8081 is open
[info] dns: 94ns, connect: 137.748µs, server: 24.994963ms, total: 25.723245ms
[info] response: HTTP/1.1 200 OK (body size: 1158)
[info] response packet [size:1357] saved to /home/djx/yakit-projects/temp/http-response-508702569.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2634102472.txt
[info] response packet (1357 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 00:56:34 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1158

<!DOCTYPE html>
<html>
<head>
    <title>SKU System</title>
</head>
<body>
    <h1>SKU System</h1>
    <table border="1">
        <thead>
            <tr>
                <th>ID</th>
                <th>SKU</th>
                <th>Name</th>
                <th>Description</th>
                <th>Details</th>
                <th>Actions</th>
            </tr>
        </thead>
        <tbody>
                            <tr>
                    <td>1</td>
                    <td>TESTINJECT1</td>
                    <td>injecttest</td>
                    <td>probe</td>
                    <td><a href="sku_product_detail.php?id=1">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="1">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                    </tbody>
    </table>
    <p><a href="index.php">Back</a></p>
</body>
</html>

``````````

## STDERR

(empty)
