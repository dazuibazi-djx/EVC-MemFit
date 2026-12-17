# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-14
- **Identifier**: accept_encoding_variation_test
- **Call ID**: 3IfoQdeLfFzdIBhVudSAqeJELaO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 8
delay-seconds: 0
headers: 'Accept-Encoding: identity'
https: "no"
max-body-size: 256
method: GET
paths: |-
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
    /post.php?id=EternalBlue
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 8
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [2/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [5/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [7/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [8/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [1/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [4/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [6/8] /post.php?id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] === Batch Request Summary ===
[info] Total: 8, Success: 8, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-462227352.txt
[info] === Batch HTTP Request Results ===
Total Requests: 8
Successful: 8
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #2 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #5 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #7 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #8 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #1 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #4 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)

--- Request #6 ---
Path: /post.php?id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:29:29 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 7600


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charse
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /post.php?id=EternalBlue                           200      7600      
[info] 2      /post.php?id=EternalBlue                           200      7600      
[info] 5      /post.php?id=EternalBlue                           200      7600      
[info] 7      /post.php?id=EternalBlue                           200      7600      
[info] 8      /post.php?id=EternalBlue                           200      7600      
[info] 1      /post.php?id=EternalBlue                           200      7600      
[info] 4      /post.php?id=EternalBlue                           200      7600      
[info] 6      /post.php?id=EternalBlue                           200      7600      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
