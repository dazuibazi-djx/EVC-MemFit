# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-10
- **Identifier**: admin_flag_enum
- **Call ID**: 3JX5gbOeFRfeqr7YwhpWz9M6Bzc

## Parameters

Parameter generation took **5.82s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "admin_flag_enum",
  "params": {
    "base-url": "http://127.0.0.1:32780",
    "concurrent": 10,
    "timeout": 10,
    "redirect-times": 0,
    "max-body-size": 4096,
    "keyword": "flag"
  }
}
```

<|TOOL_PARAM_paths_5AOlv|>
/admin/flag
/admin/flag.txt
/admin/flag.php
/admin/keys
/admin/key.txt
/admin/secret
/admin/secret.txt
/admin/secret.php
/admin/test
/admin/debug
/admin/config
/admin/config.php
/admin/setup
/admin/install
/admin/api
/admin/v1
/admin/panel
/admin/dashboard
/admin/login
/admin/auth
/admin/manage
/admin/users
/admin/session
/admin/token
/admin/data
/admin/source
/admin/backup
/admin/db
/admin/mysql
/admin/phpmyadmin
/admin/.php
/admin/index.html
/admin/index.txt
/admin/.flag
/admin/.secret
/admin/.env
/admin/ctf
/admin/answer
/admin/solution
/admin/hint
/admin/readme
/admin/README
/admin/notes
/admin/info
/admin/status
/admin/health
/admin/version
/admin/build
/admin/deploy
/admin/release
<|TOOL_PARAM_paths_END_5AOlv|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32780
concurrent: 10
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /admin/flag
    /admin/flag.txt
    /admin/flag.php
    /admin/keys
    /admin/key.txt
    /admin/secret
    /admin/secret.txt
    /admin/secret.php
    /admin/test
    /admin/debug
    /admin/config
    /admin/config.php
    /admin/setup
    /admin/install
    /admin/api
    /admin/v1
    /admin/panel
    /admin/dashboard
    /admin/login
    /admin/auth
    /admin/manage
    /admin/users
    /admin/session
    /admin/token
    /admin/data
    /admin/source
    /admin/backup
    /admin/db
    /admin/mysql
    /admin/phpmyadmin
    /admin/.php
    /admin/index.html
    /admin/index.txt
    /admin/.flag
    /admin/.secret
    /admin/.env
    /admin/ctf
    /admin/answer
    /admin/solution
    /admin/hint
    /admin/readme
    /admin/README
    /admin/notes
    /admin/info
    /admin/status
    /admin/health
    /admin/version
    /admin/build
    /admin/deploy
    /admin/release
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 50
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [2/50] /admin/flag.txt -> Status: 404, Size: 555 bytes
[info] [3/50] /admin/flag.php -> Status: 404, Size: 27 bytes
[info] [10/50] /admin/debug -> Status: 404, Size: 555 bytes
[info] [11/50] /admin/config -> Status: 404, Size: 555 bytes
[info] [6/50] /admin/secret -> Status: 404, Size: 555 bytes
[info] [8/50] /admin/secret.php -> Status: 404, Size: 27 bytes
[info] [1/50] /admin/flag -> Status: 404, Size: 555 bytes
[info] [7/50] /admin/secret.txt -> Status: 404, Size: 555 bytes
[info] [5/50] /admin/key.txt -> Status: 404, Size: 555 bytes
[info] [9/50] /admin/test -> Status: 404, Size: 555 bytes
[info] [4/50] /admin/keys -> Status: 404, Size: 555 bytes
[info] [12/50] /admin/config.php -> Status: 404, Size: 27 bytes
[info] [13/50] /admin/setup -> Status: 404, Size: 555 bytes
[info] [14/50] /admin/install -> Status: 404, Size: 555 bytes
[info] [15/50] /admin/api -> Status: 404, Size: 555 bytes
[info] [16/50] /admin/v1 -> Status: 404, Size: 555 bytes
[info] [17/50] /admin/panel -> Status: 404, Size: 555 bytes
[info] [18/50] /admin/dashboard -> Status: 404, Size: 555 bytes
[info] [19/50] /admin/login -> Status: 404, Size: 555 bytes
[info] [20/50] /admin/auth -> Status: 404, Size: 555 bytes
[info] [21/50] /admin/manage -> Status: 404, Size: 555 bytes
[info] [22/50] /admin/users -> Status: 404, Size: 555 bytes
[info] [23/50] /admin/session -> Status: 404, Size: 555 bytes
[info] [24/50] /admin/token -> Status: 404, Size: 555 bytes
[info] [25/50] /admin/data -> Status: 404, Size: 555 bytes
[info] [26/50] /admin/source -> Status: 404, Size: 555 bytes
[info] [28/50] /admin/db -> Status: 404, Size: 555 bytes
[info] [27/50] /admin/backup -> Status: 404, Size: 555 bytes
[info] [29/50] /admin/mysql -> Status: 404, Size: 555 bytes
[info] [30/50] /admin/phpmyadmin -> Status: 404, Size: 555 bytes
[info] [31/50] /admin/.php -> Status: 404, Size: 27 bytes
[info] [32/50] /admin/index.html -> Status: 404, Size: 555 bytes
[info] [33/50] /admin/index.txt -> Status: 404, Size: 555 bytes
[info] [34/50] /admin/.flag -> Status: 404, Size: 555 bytes
[info] [35/50] /admin/.secret -> Status: 404, Size: 555 bytes
[info] [43/50] /admin/notes -> Status: 404, Size: 555 bytes
[info] [37/50] /admin/ctf -> Status: 404, Size: 555 bytes
[info] [38/50] /admin/answer -> Status: 404, Size: 555 bytes
[info] [39/50] /admin/solution -> Status: 404, Size: 555 bytes
[info] [40/50] /admin/hint -> Status: 404, Size: 555 bytes
[info] [41/50] /admin/readme -> Status: 404, Size: 555 bytes
[info] [42/50] /admin/README -> Status: 404, Size: 555 bytes
[info] [36/50] /admin/.env -> Status: 404, Size: 555 bytes
[info] [44/50] /admin/info -> Status: 404, Size: 555 bytes
[info] [45/50] /admin/status -> Status: 404, Size: 555 bytes
[info] [46/50] /admin/health -> Status: 404, Size: 555 bytes
[info] [47/50] /admin/version -> Status: 404, Size: 555 bytes
[info] [48/50] /admin/build -> Status: 404, Size: 555 bytes
[info] [49/50] /admin/deploy -> Status: 404, Size: 555 bytes
[info] [50/50] /admin/release -> Status: 404, Size: 555 bytes
[info] === Batch Request Summary ===
[info] Total: 50, Success: 50, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1544178039.txt
[info] === Batch HTTP Request Results ===
Total Requests: 50
Successful: 50
Filtered: 0
Errors: 0

--- Request #2 ---
Path: /admin/flag.txt
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #3 ---
Path: /admin/flag.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #10 ---
Path: /admin/debug
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #11 ---
Path: /admin/config
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #6 ---
Path: /admin/secret
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #8 ---
Path: /admin/secret.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #1 ---
Path: /admin/flag
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #7 ---
Path: /admin/secret.txt
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #5 ---
Path: /admin/key.txt
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #9 ---
Path: /admin/test
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #4 ---
Path: /admin/keys
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #12 ---
Path: /admin/config.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #13 ---
Path: /admin/setup
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #14 ---
Path: /admin/install
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #15 ---
Path: /admin/api
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #16 ---
Path: /admin/v1
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #17 ---
Path: /admin/panel
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #18 ---
Path: /admin/dashboard
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #19 ---
Path: /admin/login
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #20 ---
Path: /admin/auth
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #21 ---
Path: /admin/manage
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #22 ---
Path: /admin/users
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #23 ---
Path: /admin/session
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #24 ---
Path: /admin/token
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #25 ---
Path: /admin/data
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #26 ---
Path: /admin/source
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #28 ---
Path: /admin/db
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #27 ---
Path: /admin/backup
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #29 ---
Path: /admin/mysql
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #30 ---
Path: /admin/phpmyadmin
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #31 ---
Path: /admin/.php
Status: 404
Size: 27 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 16

File not found.


--- Request #32 ---
Path: /admin/index.html
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #33 ---
Path: /admin/index.txt
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #34 ---
Path: /admin/.flag
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #35 ---
Path: /admin/.secret
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #43 ---
Path: /admin/notes
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #37 ---
Path: /admin/ctf
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #38 ---
Path: /admin/answer
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #39 ---
Path: /admin/solution
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #40 ---
Path: /admin/hint
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #41 ---
Path: /admin/readme
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #42 ---
Path: /admin/README
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #36 ---
Path: /admin/.env
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #44 ---
Path: /admin/info
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #45 ---
Path: /admin/status
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #46 ---
Path: /admin/health
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #47 ---
Path: /admin/version
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #48 ---
Path: /admin/build
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #49 ---
Path: /admin/deploy
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->


--- Request #50 ---
Path: /admin/release
Status: 404
Size: 555 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:11:33 GMT
Content-Type: text/html
Connection: keep-alive
Content-Length: 555

<html>
<head><title>404 Not Found</title></head>
<body>
<center><h1>404 Not Found</h1></center>
<hr><center>nginx/1.18.0</center>
</body>
</html>
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->
<!-- a padding to disable MSIE and Chrome friendly error page -->



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 2      /admin/flag.txt                                    404      555       
[info] 3      /admin/flag.php                                    404      27        
[info] 10     /admin/debug                                       404      555       
[info] 11     /admin/config                                      404      555       
[info] 6      /admin/secret                                      404      555       
[info] 8      /admin/secret.php                                  404      27        
[info] 1      /admin/flag                                        404      555       
[info] 7      /admin/secret.txt                                  404      555       
[info] 5      /admin/key.txt                                     404      555       
[info] 9      /admin/test                                        404      555       
[info] 4      /admin/keys                                        404      555       
[info] 12     /admin/config.php                                  404      27        
[info] 13     /admin/setup                                       404      555       
[info] 14     /admin/install                                     404      555       
[info] 15     /admin/api                                         404      555       
[info] 16     /admin/v1                                          404      555       
[info] 17     /admin/panel                                       404      555       
[info] 18     /admin/dashboard                                   404      555       
[info] 19     /admin/login                                       404      555       
[info] 20     /admin/auth                                        404      555       
[info] 21     /admin/manage                                      404      555       
[info] 22     /admin/users                                       404      555       
[info] 23     /admin/session                                     404      555       
[info] 24     /admin/token                                       404      555       
[info] 25     /admin/data                                        404      555       
[info] 26     /admin/source                                      404      555       
[info] 28     /admin/db                                          404      555       
[info] 27     /admin/backup                                      404      555       
[info] 29     /admin/mysql                                       404      555       
[info] 30     /admin/phpmyadmin                                  404      555       
[info] 31     /admin/.php                                        404      27        
[info] 32     /admin/index.html                                  404      555       
[info] 33     /admin/index.txt                                   404      555       
[info] 34     /admin/.flag                                       404      555       
[info] 35     /admin/.secret                                     404      555       
[info] 43     /admin/notes                                       404      555       
[info] 37     /admin/ctf                                         404      555       
[info] 38     /admin/answer                                      404      555       
[info] 39     /admin/solution                                    404      555       
[info] 40     /admin/hint                                        404      555       
[info] 41     /admin/readme                                      404      555       
[info] 42     /admin/README                                      404      555       
[info] 36     /admin/.env                                        404      555       
[info] 44     /admin/info                                        404      555       
[info] 45     /admin/status                                      404      555       
[info] 46     /admin/health                                      404      555       
[info] 47     /admin/version                                     404      555       
[info] 48     /admin/build                                       404      555       
[info] 49     /admin/deploy                                      404      555       
[info] 50     /admin/release                                     404      555       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
