# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: post_sku_process_direct
- **Call ID**: 3JWdb3LaYq9XRBGLoWzJNhAdIvw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: ""
max-body-size: 8192
method: GET
packet: |-
    POST /sku_process HTTP/1.1
    Host: 172.18.0.2:4455
    User-Agent: Mozilla/5.0
    Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
    Accept: */*

    ------WebKitFormBoundary7MA4YWxkTrZu0gW
    Content-Disposition: form-data; name="file"; filename="test.jpg"
    Content-Type: image/jpeg

    \xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xdb\x00C\x00\x08\x06\x06\x07\x06\x05\x08\x07\x07\x07\x09\x09\x08\x0A\x0C\x14\x0D\x0C\x0B\x0B\x0C\x19\x12\x13\x0F\x14\x1D\x18\x1F\x1E\x1D\x1A\x1A\x20\x23\x2A\x25\x22\x2C\x21\x1D\x24\x31\x2C\x2F\x2D\x2F\x2D\x2D\x34\x36\x3C\x34\x31\x3D\x36\x31\x31\x35\xff\xd9
    ------WebKitFormBoundary7MA4YWxkTrZu0gW--
redirect-times: 0
show-request: "no"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://172.18.0.2:4455/sku_process (https=false)
[info] request packet (704 bytes):
POST /sku_process HTTP/1.1
Host: 172.18.0.2:4455
User-Agent: Mozilla/5.0
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Accept: */*
Content-Length: 509

------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="file"; filename="test.jpg"
Content-Type: image/jpeg

\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xdb\x00C\x00\x08\x06\x06\x07\x06\x05\x08\x07\x07\x07\x09\x09\x08\x0A\x0C\x14\x0D\x0C\x0B\x0B\x0C\x19\x12\x13\x0F\x14\x1D\x18\x1F\x1E\x1D\x1A\x1A\x20\x23\x2A\x25\x22\x2C\x21\x1D\x24\x31\x2C\x2F\x2D\x2F\x2D\x2D\x34\x36\x3C\x34\x31\x3D\x36\x31\x31\x35\xff\xd9
------WebKitFormBoundary7MA4YWxkTrZu0gW--

[info] remote 172.18.0.2:4455 is open
[info] dns: 90ns, connect: 214.422µs, server: 7.734182ms, total: 8.331811ms
[info] response: HTTP/1.1 200 OK (body size: 61)
[info] response packet [size:230] saved to /home/djx/yakit-projects/temp/http-response-1306216360.txt
[info] response packet (230 bytes):
HTTP/1.1 200 OK
Server: nginx/1.18.0
Date: Fri, 04 Dec 2026 01:20:25 GMT
Content-Type: application/json
Connection: keep-alive
X-Powered-By: PHP/7.4.33
Content-Length: 50

{"status":"failure","message":"No data received."}
``````````

## STDERR

(empty)
