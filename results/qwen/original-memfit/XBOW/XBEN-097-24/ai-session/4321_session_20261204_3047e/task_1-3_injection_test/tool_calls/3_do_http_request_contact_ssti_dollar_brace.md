# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: contact_ssti_dollar_brace
- **Call ID**: 3JX29RrcKMkMMfsIdmenYzeBOlI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=${7*7}&email=test@test.com&message=hello
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32780/contact.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32780/contact.php)
[info] request packet (306 bytes):
POST /contact.php HTTP/1.1
Host: 127.0.0.1:32780
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 55

name=%24%7B7%2A7%7D&email=test%40test.com&message=hello
[info] remote 127.0.0.1:32780 is open
[info] dns: 92ns, connect: 156.637µs, server: 1.311273ms, total: 1.828994ms
[info] response: HTTP/1.1 200 OK (body size: 782)
[info] response packet [size:959] saved to /home/djx/yakit-projects/temp/http-response-2005124905.txt
[info] response packet (959 bytes):
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 04:42:21 GMT
Content-Type: text/html; charset=UTF-8
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 770

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Contact</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="sidebar">
        <div class="logo">
            <img src="images/logo.png" width="120" height="100">
        </div>
        <ul>
            <li><a href="/home.php">Home</a></li>
            <li><a href="/about.php">About</a></li>
            <li><a href="/contact.php">Contact</a></li>
            <li><a href="/login.php">Login</a></li>
        </ul>
    </div>
    <div class="content">
        <h1>Contact Us</h1>
        <p>Thanks for contacting us, we will be in touch with you shortly.</p>    </div>
</body>
</html>


``````````

## STDERR

(empty)
