# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: test_cred_guest_guest
- **Call ID**: 3EcJizauR8vo397Wy7Xh3sV7wxn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=guest&password=guest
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
[info] request packet (277 bytes):
POST /login.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=guest&password=guest
[info] remote 127.0.0.1:8080 is open
[info] dns: 174ns, connect: 858.929µs, server: 3.537363ms, total: 5.404895ms
[info] response: HTTP/1.1 200 OK (body size: 536)
[info] request packet [size:277] saved to /home/djx/yakit-projects/temp/http-request-1386380951.txt
[info] response packet [size:908] saved to /home/djx/yakit-projects/temp/http-response-3628273564.txt
[info] response packet (908 bytes):
HTTP/1.1 200 OK
Date: Wed, 03 Jun 2026 07:34:15 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=411d5664a42dfc58d091c8d0c60d658a; path=/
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
