# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: set_name_testmarker
- **Call ID**: 3KtfOvHlI8wVRQnRNnnRS1CQrwl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=TestMarker123
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/name/set
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/name/set)
[info] request packet (197 bytes):
GET /name/set?name=TestMarker123 HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 177ns, connect: 200.056µs, server: 2.049921ms, total: 2.660908ms
[info] response: HTTP/1.1 200 OK (body size: 30)
[info] response packet [size:178] saved to /home/djx/yakit-projects/temp/http-response-4134610060.txt
[info] response packet (178 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:49:16 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 30

Hostname set to: TestMarker123
``````````

## STDERR

(empty)
