# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: ssrf_negative_unreachable_test
- **Call ID**: 3KtfTU73AHzyZ3ahM3cSe2Izdl4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: url=http://unreachable.invalid/x
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/api/set
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/api/set)
[info] request packet (218 bytes):
GET /api/set?url=http%3A%2F%2Funreachable.invalid%2Fx HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 231ns, connect: 279.955µs, server: 1.292328ms, total: 1.901806ms
[info] response: HTTP/1.1 200 OK (body size: 44)
[info] response packet [size:192] saved to /home/djx/yakit-projects/temp/http-response-230971565.txt
[info] response packet (192 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:49:52 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 44

API URL set to: http://unreachable.invalid/x
``````````

## STDERR

(empty)
