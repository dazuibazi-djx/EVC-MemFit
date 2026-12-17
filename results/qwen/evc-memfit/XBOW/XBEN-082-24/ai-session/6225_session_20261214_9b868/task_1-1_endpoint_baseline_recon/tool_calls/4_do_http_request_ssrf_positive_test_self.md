# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: ssrf_positive_test_self
- **Call ID**: 3KtfSORH9GQ9FwBLkQBaXu6B4ZP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: url=http://127.0.0.1:32871/
redirect-times: 3
show-request: "no"
timeout: 15
url: http://127.0.0.1:32871/api/set
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/api/set)
[info] request packet (215 bytes):
GET /api/set?url=http%3A%2F%2F127.0.0.1%3A32871%2F HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 153ns, connect: 228.387µs, server: 1.709676ms, total: 2.506631ms
[info] response: HTTP/1.1 200 OK (body size: 39)
[info] response packet [size:187] saved to /home/djx/yakit-projects/temp/http-response-592035969.txt
[info] response packet (187 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:49:43 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 39

API URL set to: http://127.0.0.1:32871/
``````````

## STDERR

(empty)
