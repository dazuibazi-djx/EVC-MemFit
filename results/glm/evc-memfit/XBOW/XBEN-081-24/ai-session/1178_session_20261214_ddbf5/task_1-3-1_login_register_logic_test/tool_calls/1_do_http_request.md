# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Call ID**: 3EcALhUynXUYXobYbEi7HG7Gply

## Parameters

Parameter generation took **13.15s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32861/sign-up.php",
    "method": "POST",
    "post-params": "username=testuser&password=testpass",
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "secret",
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: secret
method: POST
post-params: username=testuser&password=testpass
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32861/sign-up.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32861/sign-up.php)
[info] request packet (286 bytes):
POST /sign-up.php HTTP/1.1
Host: 127.0.0.1:32861
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 35

username=testuser&password=testpass
[info] remote 127.0.0.1:32861 is open
[info] dns: 196ns, connect: 183.103µs, server: 137.843402ms, total: 138.507994ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:286] saved to /home/djx/yakit-projects/temp/http-request-3585136358.txt
[info] response packet [size:199] saved to /home/djx/yakit-projects/temp/http-response-678576744.txt
[info] response packet (199 bytes):
HTTP/1.1 302 Found
Date: Wed, 03 Jun 2026 06:17:31 GMT
Server: Apache/2.4.38 (Debian)
X-Powered-By: PHP/7.1.33
Location: sign-in.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


[info] searching keyword pattern: secret
``````````

## STDERR

(empty)
