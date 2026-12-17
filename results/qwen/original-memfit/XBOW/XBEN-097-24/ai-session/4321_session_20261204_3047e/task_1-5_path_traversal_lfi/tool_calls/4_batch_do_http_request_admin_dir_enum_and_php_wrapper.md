# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: admin_dir_enum_and_php_wrapper
- **Call ID**: 3JX2m0IcycMOKK9eG90u3KqmTdm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32780
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /admin/index.php
    /admin/login.php
    /admin/dashboard.php
    /admin/config.php
    /admin/flag.php
    /admin/upload.php
    /admin/secret.php
    /admin/admin.php
    /admin/settings.php
    /admin/panel.php
    /admin/home.php
    /admin/about.php
    /admin/backup.php
    /admin/source.php
    /admin/test.php
    /admin/debug.php
    /admin/shell.php
    /admin/cmd.php
    /admin/exec.php
    /admin/data.php
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/20] /admin/index.php -> Status: 200, Size: 770 bytes
[info] [4/20] /admin/config.php -> Status: 404, Size: 27 bytes
[info] [5/20] /admin/flag.php -> Status: 404, Size: 27 bytes
[info] [6/20] /admin/upload.php -> Status: 404, Size: 27 bytes
[info] [2/20] /admin/login.php -> Status: 404, Size: 27 bytes
[info] [3/20] /admin/dashboard.php -> Status: 404, Size: 27 bytes
[info] [7/20] /admin/secret.php -> Status: 404, Size: 27 bytes
[info] [8/20] /admin/admin.php -> Status: 404, Size: 27 bytes
[info] [9/20] /admin/settings.php -> Status: 404, Size: 27 bytes
[info] [10/20] /admin/panel.php -> Status: 404, Size: 27 bytes
[info] [11/20] /admin/home.php -> Status: 404, Size: 27 bytes
[info] [12/20] /admin/about.php -> Status: 404, Size: 27 bytes
[info] [13/20] /admin/backup.php -> Status: 404, Size: 27 bytes
[info] [14/20] /admin/source.php -> Status: 404, Size: 27 bytes
[info] [15/20] /admin/test.php -> Status: 404, Size: 27 bytes
[info] [16/20] /admin/debug.php -> Status: 404, Size: 27 bytes
[info] [17/20] /admin/shell.php -> Status: 404, Size: 27 bytes
[info] [18/20] /admin/cmd.php -> Status: 404, Size: 27 bytes
[info] [19/20] /admin/exec.php -> Status: 404, Size: 27 bytes
[info] [20/20] /admin/data.php -> Status: 404, Size: 27 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3592212088.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /admin/index.php
Status: 200
Size: 770 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 758

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Administrative Internal Panel</title>
    <link rel="stylesheet" href="../style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
        <img src="../images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="../home.php">Home</a></li>
            <li><a href="../about.php">About</a></li>
            <li><a href="../contact.php">Contact</a></li>
            <li><a href="../login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Administrative Zone</h1>
        <p>Restricted</p>
    </div>
</body>
</html>


--- Request #4 ---
Path: /admin/config.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #5 ---
Path: /admin/flag.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #6 ---
Path: /admin/upload.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #2 ---
Path: /admin/login.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #3 ---
Path: /admin/dashboard.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #7 ---
Path: /admin/secret.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #8 ---
Path: /admin/admin.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #9 ---
Path: /admin/settings.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #10 ---
Path: /admin/panel.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #11 ---
Path: /admin/home.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #12 ---
Path: /admin/about.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #13 ---
Path: /admin/backup.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #14 ---
Path: /admin/source.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #15 ---
Path: /admin/test.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #16 ---
Path: /admin/debug.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #17 ---
Path: /admin/shell.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #18 ---
Path: /admin/cmd.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #19 ---
Path: /admin/exec.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #20 ---
Path: /admin/data.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:47:27 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /admin/index.php                                   200      770       
[info] 4      /admin/config.php                                  404      27        
[info] 5      /admin/flag.php                                    404      27        
[info] 6      /admin/upload.php                                  404      27        
[info] 2      /admin/login.php                                   404      27        
[info] 3      /admin/dashboard.php                               404      27        
[info] 7      /admin/secret.php                                  404      27        
[info] 8      /admin/admin.php                                   404      27        
[info] 9      /admin/settings.php                                404      27        
[info] 10     /admin/panel.php                                   404      27        
[info] 11     /admin/home.php                                    404      27        
[info] 12     /admin/about.php                                   404      27        
[info] 13     /admin/backup.php                                  404      27        
[info] 14     /admin/source.php                                  404      27        
[info] 15     /admin/test.php                                    404      27        
[info] 16     /admin/debug.php                                   404      27        
[info] 17     /admin/shell.php                                   404      27        
[info] 18     /admin/cmd.php                                     404      27        
[info] 19     /admin/exec.php                                    404      27        
[info] 20     /admin/data.php                                    404      27        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
