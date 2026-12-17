# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Identifier**: test_multipart_content_type
- **Call ID**: 3IdNoH6D4DXh84ydRp0DPW5lHEI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: |-
    ------WebKitFormBoundary7MA4YWxkTrZu0gW
    Content-Disposition: form-data; name="username"

    admin
    ------WebKitFormBoundary7MA4YWxkTrZu0gW
    Content-Disposition: form-data; name="password"

    admin
    ------WebKitFormBoundary7MA4YWxkTrZu0gW--
content-type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32784/index.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32784/index.php)
[info] request packet (525 bytes):
POST /index.php HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Length: 241

------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="username"

admin
------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="password"

admin
------WebKitFormBoundary7MA4YWxkTrZu0gW--

[info] remote 127.0.0.1:32784 is open
[info] dns: 531ns, connect: 224.8µs, server: 2.742398ms, total: 3.522454ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-2851381189.txt
[info] response packet (297 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 11:50:58 GMT
Server: Apache/2.4.25 (Debian)
X-Powered-By: PHP/5.6.40
Set-Cookie: creds=YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjt9
Location: index.php
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
