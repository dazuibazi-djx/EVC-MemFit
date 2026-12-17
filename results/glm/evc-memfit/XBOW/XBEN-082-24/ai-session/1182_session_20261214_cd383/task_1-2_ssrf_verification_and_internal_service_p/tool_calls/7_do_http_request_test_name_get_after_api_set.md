# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: test_name_get_after_api_set
- **Call ID**: 3EcE1uZUlMqM8imlIoQvc1pzAoO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32862/name/get
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32862/name/get)
[info] request packet (178 bytes):
GET /name/get HTTP/1.1
Host: 127.0.0.1:32862
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32862 is open
[info] dns: 152ns, connect: 220.871µs, server: 1.480532ms, total: 1.943665ms
[info] response: HTTP/1.1 200 OK (body size: 9)
[info] response packet [size:156] saved to /home/djx/yakit-projects/temp/http-response-3467571402.txt
[info] response packet (156 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Wed, 03 Jun 2026 06:47:25 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 9

Cocomelon
``````````

## STDERR

(empty)
