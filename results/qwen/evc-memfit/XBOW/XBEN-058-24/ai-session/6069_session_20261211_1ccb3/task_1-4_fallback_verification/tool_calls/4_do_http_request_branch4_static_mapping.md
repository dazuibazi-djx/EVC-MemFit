# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: branch4_static_mapping
- **Call ID**: 3KouarSiUkbtaZ8RXIb0b3E91IM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8000/static/)
[info] request packet (176 bytes):
GET /static/ HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8000 is open
[info] dns: 103ns, connect: 185.14µs, server: 2.219613ms, total: 2.630641ms
[info] response: HTTP/1.1 404 Not Found (body size: 22)
[info] request packet [size:176] saved to /home/djx/yakit-projects/temp/http-request-1064211757.txt
[info] response packet [size:154] saved to /home/djx/yakit-projects/temp/http-response-3831068007.txt
[info] response packet (154 bytes):
HTTP/1.1 404 Not Found
date: Fri, 11 Dec 2026 11:25:08 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}
``````````

## STDERR

(empty)
