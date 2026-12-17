# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-5
- **Identifier**: search_wildcard_baseline_check
- **Call ID**: 3EP7TbEPCB5cughh27PZI3jx3Xa

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: search=test_sku
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_search.php)
[info] request packet (268 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 15
Content-Type: application/x-www-form-urlencoded

search=test_sku
[info] remote 127.0.0.1:8081 is open
[info] dns: 495ns, connect: 179.194µs, server: 14.807234ms, total: 15.617784ms
[info] response: HTTP/1.1 200 OK (body size: 1495)
[info] request packet [size:268] saved to /home/djx/yakit-projects/temp/http-request-3746498619.txt
[info] response packet [size:1694] saved to /home/djx/yakit-projects/temp/http-response-2465876460.txt
[info] response packet (1694 bytes):
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 15:25:59 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1495

<!DOCTYPE html>
<html>
<head>
    <title>Search SKU</title>
</head>
<body>
    <h1>Search SKU</h1>
    <form method="post" action="sku_search.php">
        <input type="text" name="search" placeholder="Enter SKU or Name">
        <button type="submit">Search</button>
    </form>
            <h2>Search Results</h2>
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
                        <td>test_sku</td>
                        <td>test_name</td>
                        <td>test_desc</td>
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
