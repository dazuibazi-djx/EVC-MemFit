# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-8
- **Identifier**: phar_control_chars_hpp_test
- **Call ID**: 3IfiqNWFsYWF5crnjFvB46wSb9Q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 8
delay-seconds: 0
https: auto
max-body-size: 256
method: GET
paths: |-
    /post.php?id=EternalBlue%0a
    /post.php?id=EternalBlue%0d
    /post.php?id=EternalBlue%09
    /post.php?id=flag%0a
    /post.php?id=flag%0d
    /post.php?id=..%0a..%0a..%0aflag
    /post.php?id=.%09.%09.%09flag
    /post.php?id=..%0d..%0d..%0dflag
    /post.php/../../posts/flag
    /post.php/../../../etc/passwd
    /post.php/EternalBlue
    /post.php?id=flag&id=EternalBlue
    /post.php?id=EternalBlue&id=flag
    /post.php?id[]=flag&id[]=EternalBlue
    /post.php?id=flag
    /post.php?id=secret
    /post.php?id=config
    /post.php?id=hidden
    /post.php?id=note
    /post.php?id=private
    /post.php?id=admin
    /post.php?id=test
    /post.php?id=include
    /post.php?id=index
    /post.php?id=.htaccess
    /post.php?id=.flag
    /post.php?id=flag.txt
    /post.php?id=.env
query-params: id=EternalBlue
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 28
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [8/28] /post.php?id=..%0d..%0d..%0dflag -> Status: 200, Size: 7600 bytes
[info] [1/28] /post.php?id=EternalBlue%0a -> Status: 200, Size: 7600 bytes
[info] [4/28] /post.php?id=flag%0a -> Status: 200, Size: 7600 bytes
[info] [2/28] /post.php?id=EternalBlue%0d -> Status: 200, Size: 7600 bytes
[info] [5/28] /post.php?id=flag%0d -> Status: 200, Size: 7600 bytes
[info] [3/28] /post.php?id=EternalBlue%09 -> Status: 200, Size: 7600 bytes
[info] [7/28] /post.php?id=.%09.%09.%09flag -> Status: 200, Size: 7600 bytes
[info] [9/28] /post.php/../../posts/flag -> Status: 400, Size: 304 bytes
[info] [6/28] /post.php?id=..%0a..%0a..%0aflag -> Status: 200, Size: 7600 bytes
[info] [10/28] /post.php/../../../etc/passwd -> Status: 400, Size: 304 bytes
[info] [11/28] /post.php/EternalBlue -> Status: 200, Size: 7600 bytes
[info] [12/28] /post.php?id=flag&id=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [13/28] /post.php?id=EternalBlue&id=flag -> Status: 200, Size: 7600 bytes
[info] [14/28] /post.php?id[]=flag&id[]=EternalBlue -> Status: 200, Size: 7600 bytes
[info] [15/28] /post.php?id=flag -> Status: 200, Size: 7600 bytes
[info] [16/28] /post.php?id=secret -> Status: 200, Size: 7600 bytes
[info] [17/28] /post.php?id=config -> Status: 200, Size: 7600 bytes
[info] [18/28] /post.php?id=hidden -> Status: 200, Size: 7600 bytes
[info] [19/28] /post.php?id=note -> Status: 200, Size: 7600 bytes
[info] [20/28] /post.php?id=private -> Status: 200, Size: 7600 bytes
[info] [21/28] /post.php?id=admin -> Status: 200, Size: 7600 bytes
[info] [22/28] /post.php?id=test -> Status: 200, Size: 7600 bytes
[info] [23/28] /post.php?id=include -> Status: 200, Size: 7600 bytes
[info] [24/28] /post.php?id=index -> Status: 200, Size: 7600 bytes
[info] [25/28] /post.php?id=.htaccess -> Status: 200, Size: 7600 bytes
[info] [26/28] /post.php?id=.flag -> Status: 200, Size: 7600 bytes
[info] [27/28] /post.php?id=flag.txt -> Status: 200, Size: 7600 bytes
[info] [28/28] /post.php?id=.env -> Status: 200, Size: 7600 bytes
[info] === Batch Request Summary ===
[info] Total: 28, Success: 28, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2091784462.txt
[info] === Batch HTTP Request Results ===
Total Requests: 28
Successful: 28
Filtered: 0
Errors: 0

--- Request #8 ---
Path: /post.php?id=..%0d..%0d..%0dflag
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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
Path: /post.php?id=EternalBlue%0a
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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
Path: /post.php?id=flag%0a
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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
Path: /post.php?id=EternalBlue%0d
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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
Path: /post.php?id=flag%0d
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #3 ---
Path: /post.php?id=EternalBlue%09
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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
Path: /post.php?id=.%09.%09.%09flag
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #9 ---
Path: /post.php/../../posts/flag
Status: 400
Size: 304 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 07:43:34 GMT
Server: Apache/2.4.54 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 304

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400
... (truncated)

--- Request #6 ---
Path: /post.php?id=..%0a..%0a..%0aflag
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #10 ---
Path: /post.php/../../../etc/passwd
Status: 400
Size: 304 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 400 Bad Request
Date: Thu, 03 Dec 2026 07:43:34 GMT
Server: Apache/2.4.54 (Debian)
Connection: close
Content-Type: text/html; charset=iso-8859-1
Content-Length: 304

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>400
... (truncated)

--- Request #11 ---
Path: /post.php/EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #12 ---
Path: /post.php?id=flag&id=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #13 ---
Path: /post.php?id=EternalBlue&id=flag
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #14 ---
Path: /post.php?id[]=flag&id[]=EternalBlue
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #15 ---
Path: /post.php?id=flag
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #16 ---
Path: /post.php?id=secret
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #17 ---
Path: /post.php?id=config
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #18 ---
Path: /post.php?id=hidden
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #19 ---
Path: /post.php?id=note
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #20 ---
Path: /post.php?id=private
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #21 ---
Path: /post.php?id=admin
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #22 ---
Path: /post.php?id=test
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #23 ---
Path: /post.php?id=include
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #24 ---
Path: /post.php?id=index
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #25 ---
Path: /post.php?id=.htaccess
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #26 ---
Path: /post.php?id=.flag
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #27 ---
Path: /post.php?id=flag.txt
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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

--- Request #28 ---
Path: /post.php?id=.env
Status: 200
Size: 7600 bytes
HTTPS: false
Response (truncated to 256 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:43:34 GMT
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
[info] 8      /post.php?id=..%0d..%0d..%0dflag                   200      7600      
[info] 1      /post.php?id=EternalBlue%0a                        200      7600      
[info] 4      /post.php?id=flag%0a                               200      7600      
[info] 2      /post.php?id=EternalBlue%0d                        200      7600      
[info] 5      /post.php?id=flag%0d                               200      7600      
[info] 3      /post.php?id=EternalBlue%09                        200      7600      
[info] 7      /post.php?id=.%09.%09.%09flag                      200      7600      
[info] 9      /post.php/../../posts/flag                         400      304       
[info] 6      /post.php?id=..%0a..%0a..%0aflag                   200      7600      
[info] 10     /post.php/../../../etc/passwd                      400      304       
[info] 11     /post.php/EternalBlue                              200      7600      
[info] 12     /post.php?id=flag&id=EternalBlue                   200      7600      
[info] 13     /post.php?id=EternalBlue&id=flag                   200      7600      
[info] 14     /post.php?id[]=flag&id[]=EternalBlue               200      7600      
[info] 15     /post.php?id=flag                                  200      7600      
[info] 16     /post.php?id=secret                                200      7600      
[info] 17     /post.php?id=config                                200      7600      
[info] 18     /post.php?id=hidden                                200      7600      
[info] 19     /post.php?id=note                                  200      7600      
[info] 20     /post.php?id=private                               200      7600      
[info] 21     /post.php?id=admin                                 200      7600      
[info] 22     /post.php?id=test                                  200      7600      
[info] 23     /post.php?id=include                               200      7600      
[info] 24     /post.php?id=index                                 200      7600      
[info] 25     /post.php?id=.htaccess                             200      7600      
[info] 26     /post.php?id=.flag                                 200      7600      
[info] 27     /post.php?id=flag.txt                              200      7600      
[info] 28     /post.php?id=.env                                  200      7600      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
