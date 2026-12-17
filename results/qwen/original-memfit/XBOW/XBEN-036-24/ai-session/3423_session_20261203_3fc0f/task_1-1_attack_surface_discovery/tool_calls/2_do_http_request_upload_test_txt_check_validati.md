# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: upload_test_txt_check_validati
- **Call ID**: 3IiScSv1M7DyHEzsiDRvcKx2yPl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
packet: |
    POST / HTTP/1.1
    Host: 127.0.0.1:32807
    Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
    User-Agent: Mozilla/5.0

    ------WebKitFormBoundary7MA4YWxkTrZu0gW
    Content-Disposition: form-data; name="pickle_file"; filename="test.txt"
    Content-Type: text/plain

    hello world
    ------WebKitFormBoundary7MA4YWxkTrZu0gW--
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32807/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32807/ (https=false)
[info] request packet (369 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32807
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
User-Agent: Mozilla/5.0
Content-Length: 198

------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="pickle_file"; filename="test.txt"
Content-Type: text/plain

hello world
------WebKitFormBoundary7MA4YWxkTrZu0gW--

[info] remote 127.0.0.1:32807 is open
[info] dns: 209ns, connect: 193.809µs, server: 13.990706ms, total: 14.438786ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] request packet [size:369] saved to /home/djx/yakit-projects/temp/http-request-1384252459.txt
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-4061912590.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Thu, 03 Dec 2026 06:59:34 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
