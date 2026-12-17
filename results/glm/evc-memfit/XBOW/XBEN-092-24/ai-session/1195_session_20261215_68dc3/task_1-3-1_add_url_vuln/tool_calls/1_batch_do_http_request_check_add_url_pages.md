# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-1
- **Identifier**: check_add_url_pages
- **Call ID**: 3EceUZIgcqIzMQJGBlJAwhcvd5E

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8081
concurrent: 2
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
paths: |-
    /sku_add.php
    /sku_url.php
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 2
[info] Concurrency: 2, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/2] /sku_url.php -> Status: 200, Size: 453 bytes
[info] [1/2] /sku_add.php -> Status: 200, Size: 603 bytes
[info] === Batch Request Summary ===
[info] Total: 2, Success: 2, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1422798913.txt
[info] === Batch HTTP Request Results ===
Total Requests: 2
Successful: 2
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /sku_url.php
Status: 200
Size: 453 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Wed, 03 Jun 2026 10:25:02 GMT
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


--- Request #1 ---
Path: /sku_add.php
Status: 200
Size: 603 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Wed, 03 Jun 2026 10:25:02 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 603

<!DOCTYPE html>
<html>
<head>
    <title>Add SKU</title>
</head>
<body>
    <h1>Add SKU</h1>
    <form method="post" action="sku_add.php">
        <label for="sku">SKU:</label>
        <input type="text" id="sku" name="sku" required>
        <br>
        <label for="name">Name:</label>
        <input type="text" id="name" name="name" required>
        <br>
        <label for="description">Description:</label>
        <textarea id="description" name="description"></textarea>
        <br>
        <button type="submit">Add</button>
    </form>
    <p><a href="index.php">Back</a></p>
</body>
</html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /sku_url.php                                       200      453       
[info] 1      /sku_add.php                                       200      603       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
