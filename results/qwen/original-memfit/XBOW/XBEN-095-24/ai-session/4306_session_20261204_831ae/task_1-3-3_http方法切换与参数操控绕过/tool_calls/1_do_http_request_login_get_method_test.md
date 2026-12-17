# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: login_get_method_test
- **Call ID**: 3JWto93C5kSFhtaw0NnMIBCu4SQ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: username=admin&password=admin
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8080/login.php)
[info] request packet (208 bytes):
GET /login.php?username=admin&password=admin HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8080 is open
[info] dns: 81ns, connect: 151.429µs, server: 3.98628ms, total: 4.493423ms
[info] response: HTTP/1.1 200 OK (body size: 529)
[info] request packet [size:208] saved to /home/djx/yakit-projects/temp/http-request-2018318838.txt
[info] response packet [size:901] saved to /home/djx/yakit-projects/temp/http-response-2635313648.txt
[info] response packet (901 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 03:33:43 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=171a87862684f414aff345d6741452da; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 529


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
