# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-5
- **Identifier**: test_login_extra_params_forgot
- **Call ID**: 3JWvSL1lDfUTCvT89lqjXP3T85f

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=&password=&forgot=1
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/login.php)
[info] request packet (276 bytes):
POST /login.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 28

username=&password=&forgot=1
[info] remote 127.0.0.1:8080 is open
[info] dns: 178ns, connect: 275.044µs, server: 3.775342ms, total: 5.058629ms
[info] response: HTTP/1.1 200 OK (body size: 536)
[info] request packet [size:276] saved to /home/djx/yakit-projects/temp/http-request-545813343.txt
[info] response packet [size:908] saved to /home/djx/yakit-projects/temp/http-response-3950800601.txt
[info] response packet (908 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:47:18 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=31d74b89ec24860fe235935893070485; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>
``````````

## STDERR

(empty)
