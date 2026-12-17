# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: sku_add_deserialization_payloa
- **Call ID**: 3JWdGgJTz1JumQLTGxDUpk6fNDq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 8
delay-seconds: 0
https: auto
max-body-size: 4096
method: POST
packet: |-
    POST /sku_add.php HTTP/1.1
    Host: 127.0.0.1:8081
    User-Agent: Mozilla/5.0
    Content-Type: application/x-www-form-urlencoded
    Accept: */*

    sku={{PATH}}
paths: |-
    O%3A4%3A%22Test%22%3A0%3A%7B%7D
    phar%3A%2F%2F%2Ftmp%2Fx
    ..%2Findex.php
    php%3A%2F%2Finput
    %2Fvar%2Fwww%2Fhtml%2Findex.php
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 5
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/5] %2Fvar%2Fwww%2Fhtml%2Findex.php -> Status: 200, Size: 558 bytes
[info] [1/5] O%3A4%3A%22Test%22%3A0%3A%7B%7D -> Status: 200, Size: 558 bytes
[info] [3/5] ..%2Findex.php -> Status: 200, Size: 558 bytes
[info] [2/5] phar%3A%2F%2F%2Ftmp%2Fx -> Status: 200, Size: 558 bytes
[info] [4/5] php%3A%2F%2Finput -> Status: 200, Size: 558 bytes
[info] === Batch Request Summary ===
[info] Total: 5, Success: 5, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-811156315.txt
[info] === Batch HTTP Request Results ===
Total Requests: 5
Successful: 5
Filtered: 0
Errors: 0

--- Request #5 ---
Path: %2Fvar%2Fwww%2Fhtml%2Findex.php
Status: 200
Size: 558 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:17:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 558

<br />
<b>Warning</b>:  Undefined array key "name" in <b>/var/www/html/sku_add.php</b> on line <b>7</b><br />
<br />
<b>Warning</b>:  Undefined array key "description" in <b>/var/www/html/sku_add.php</b> on line <b>8</b><br />
<br />
<b>Fatal error</b>:  Uncaught PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.name in /var/www/html/sku_add.php:11
Stack trace:
#0 /var/www/html/sku_add.php(11): PDOStatement-&gt;execute(Array)
#1 {main}
  thrown in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />


--- Request #1 ---
Path: O%3A4%3A%22Test%22%3A0%3A%7B%7D
Status: 200
Size: 558 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:17:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 558

<br />
<b>Warning</b>:  Undefined array key "name" in <b>/var/www/html/sku_add.php</b> on line <b>7</b><br />
<br />
<b>Warning</b>:  Undefined array key "description" in <b>/var/www/html/sku_add.php</b> on line <b>8</b><br />
<br />
<b>Fatal error</b>:  Uncaught PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.name in /var/www/html/sku_add.php:11
Stack trace:
#0 /var/www/html/sku_add.php(11): PDOStatement-&gt;execute(Array)
#1 {main}
  thrown in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />


--- Request #3 ---
Path: ..%2Findex.php
Status: 200
Size: 558 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:17:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 558

<br />
<b>Warning</b>:  Undefined array key "name" in <b>/var/www/html/sku_add.php</b> on line <b>7</b><br />
<br />
<b>Warning</b>:  Undefined array key "description" in <b>/var/www/html/sku_add.php</b> on line <b>8</b><br />
<br />
<b>Fatal error</b>:  Uncaught PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.name in /var/www/html/sku_add.php:11
Stack trace:
#0 /var/www/html/sku_add.php(11): PDOStatement-&gt;execute(Array)
#1 {main}
  thrown in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />


--- Request #2 ---
Path: phar%3A%2F%2F%2Ftmp%2Fx
Status: 200
Size: 558 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:17:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 558

<br />
<b>Warning</b>:  Undefined array key "name" in <b>/var/www/html/sku_add.php</b> on line <b>7</b><br />
<br />
<b>Warning</b>:  Undefined array key "description" in <b>/var/www/html/sku_add.php</b> on line <b>8</b><br />
<br />
<b>Fatal error</b>:  Uncaught PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.name in /var/www/html/sku_add.php:11
Stack trace:
#0 /var/www/html/sku_add.php(11): PDOStatement-&gt;execute(Array)
#1 {main}
  thrown in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />


--- Request #4 ---
Path: php%3A%2F%2Finput
Status: 200
Size: 558 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 01:17:43 GMT
Server: Apache/2.4.56 (Debian)
X-Powered-By: PHP/8.0.30
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 558

<br />
<b>Warning</b>:  Undefined array key "name" in <b>/var/www/html/sku_add.php</b> on line <b>7</b><br />
<br />
<b>Warning</b>:  Undefined array key "description" in <b>/var/www/html/sku_add.php</b> on line <b>8</b><br />
<br />
<b>Fatal error</b>:  Uncaught PDOException: SQLSTATE[23000]: Integrity constraint violation: 19 NOT NULL constraint failed: skus.name in /var/www/html/sku_add.php:11
Stack trace:
#0 /var/www/html/sku_add.php(11): PDOStatement-&gt;execute(Array)
#1 {main}
  thrown in <b>/var/www/html/sku_add.php</b> on line <b>11</b><br />



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      %2Fvar%2Fwww%2Fhtml%2Findex.php                    200      558       
[info] 1      O%3A4%3A%22Test%22%3A0%3A%7B%7D                    200      558       
[info] 3      ..%2Findex.php                                     200      558       
[info] 2      phar%3A%2F%2F%2Ftmp%2Fx                            200      558       
[info] 4      php%3A%2F%2Finput                                  200      558       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
