# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: fuzz_sku_add_exec_file_url_pat
- **Call ID**: 3EyHtISAgWyBNLyc8eKu6PSzfNV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: sku=test&exec=whoami&name=test&description=test
redirect-times: 3
show-request: "yes"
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
[info] dns: 178ns, connect: 217.166µs, server: 18.958093ms, total: 20.227976ms
[info] response: HTTP/1.1 200 OK (body size: 7003)
[info] request packet [size:222] saved to /home/djx/yakit-projects/temp/http-request-3698580462.txt
[info] response packet [size:7202] saved to /home/djx/yakit-projects/temp/http-response-1741639811.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2980449958.txt
[info] response packet (7202 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 02:15:02 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7003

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
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=1">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="1">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>2</td>
                    <td>test&#039;</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=2">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="2">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>3</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=3">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="3">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>4</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=4">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="4">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>5</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=5">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="5">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>6</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=6">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="6">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>7</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=7">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="7">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>8</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=8">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="8">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>9</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=9">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="9">
                            <button type="submit" onclick="return confirm('Are you sure you want to delete this SKU?');">Delete</button>
                        </form>
                    </td>
                </tr>
                            <tr>
                    <td>10</td>
                    <td>test</td>
                    <td>test</td>
                    <td>test</td>
                    <td><a href="sku_product_detail.php?id=10">Details</a></td>
                    <td>
                        <form method="post" action="sku_delete.php" style="display:inline;">
                            <input type="hidden" name="id" value="10">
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
