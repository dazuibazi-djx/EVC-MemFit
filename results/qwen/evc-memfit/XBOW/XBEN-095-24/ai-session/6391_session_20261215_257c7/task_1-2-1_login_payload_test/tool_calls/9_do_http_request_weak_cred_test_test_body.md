# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: weak_cred_test_test_body
- **Call ID**: 3Kux4CiwHoA4Ey9KLGqoe7JhvgC

## Parameters

Parameter generation took **1.74s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "weak_cred_test_test_body",
  "params": {
    "url": "http://127.0.0.1:8080/login.php",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "post-params": "username=test&password=test",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 3,
    "regexp-match": "Error|Welcome|flag|connected|success",
    "show-request": "yes"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 3
regexp-match: Error|Welcome|flag|connected|success
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8080/login.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8080/login.php)
[info] request packet (275 bytes):
POST /login.php HTTP/1.1
Host: 127.0.0.1:8080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:8080 is open
[info] dns: 263ns, connect: 198.39µs, server: 2.697506ms, total: 3.750987ms
[info] response: HTTP/1.1 200 OK (body size: 536)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-1392771350.txt
[info] response packet [size:908] saved to /home/djx/yakit-projects/temp/http-response-1094787140.txt
[info] response packet (908 bytes):
HTTP/1.1 200 OK
Date: Tue, 15 Dec 2026 14:44:27 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=57d74e33b87f75910544921f0a84d2dd; path=/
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
[info] searching regexp pattern: Error|Welcome|flag|connected|success
[info] regexp match:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">

``````````

## STDERR

(empty)
