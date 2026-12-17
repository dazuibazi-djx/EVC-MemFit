# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: ssti_raw_name
- **Call ID**: 3JX5oKmeyuPEfDzc2Zp8mUvfXmE

## Parameters

Parameter generation took **4.76s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "ssti_raw_name",
  "params": {
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "keyword": "49",
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_packet_iZQrp|>
POST /contact.php HTTP/1.1
Host: 127.0.0.1:32780
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 44

name=${7*7}&email=test@test.com&message=hello
<|TOOL_PARAM_packet_END_iZQrp|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
packet: |-
    POST /contact.php HTTP/1.1
    Host: 127.0.0.1:32780
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Content-Type: application/x-www-form-urlencoded
    Content-Length: 44

    name=${7*7}&email=test@test.com&message=hello
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32780/contact.php (https=false)
[info] request packet (296 bytes):
POST /contact.php HTTP/1.1
Host: 127.0.0.1:32780
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 45

name=${7*7}&email=test@test.com&message=hello
[info] remote 127.0.0.1:32780 is open
[info] dns: 197ns, connect: 516.22µs, server: 623.246µs, total: 1.421469ms
[info] response: HTTP/1.1 200 OK (body size: 782)
[info] request packet [size:296] saved to /home/djx/yakit-projects/temp/http-request-3605646204.txt
[info] response packet [size:959] saved to /home/djx/yakit-projects/temp/http-response-210405114.txt
[info] response packet (959 bytes):
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 05:12:35 GMT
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


[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
