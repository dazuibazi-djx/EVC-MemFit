# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: test_sku_search_pagination_par
- **Call ID**: 3EyIKoN1jJXVysUh9wvWQhSbXgd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: search=test&page=1&limit=5&offset=0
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
[info] request packet (288 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 35

search=test&page=1&limit=5&offset=0
[info] remote 127.0.0.1:8081 is open
[info] dns: 155ns, connect: 443.957µs, server: 26.398514ms, total: 27.366071ms
[info] response: HTTP/1.1 200 OK (body size: 7844)
[info] request packet [size:288] saved to /home/djx/yakit-projects/temp/http-request-1143645653.txt
[info] response packet [size:8043] saved to /home/djx/yakit-projects/temp/http-response-3512790097.txt
[info] response packet (8043 bytes):
HTTP/1.1 200 OK
Date: Thu, 11 Jun 2026 02:18:40 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7844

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
