# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: set_url_to_self_name
- **Call ID**: 3JOFxDGc3VmdhIZg5dUuAKHwfi8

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
url: http://127.0.0.1:32769/api/set?url=http://127.0.0.1:32769/name
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32769/api/set?url=http://127.0.0.1:32769/name)
[info] request packet (209 bytes):
GET /api/set?url=http://127.0.0.1:32769/name HTTP/1.1
Host: 127.0.0.1:32769
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32769 is open
[info] dns: 108ns, connect: 162.711µs, server: 1.216094ms, total: 1.608681ms
[info] response: HTTP/1.1 200 OK (body size: 43)
[info] response packet [size:191] saved to /home/djx/yakit-projects/temp/http-response-3524895741.txt
[info] response packet (191 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:07:31 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 43

API URL set to: http://127.0.0.1:32769/name
``````````

## STDERR

(empty)
