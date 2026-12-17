# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: vary_api_set_url_probe
- **Call ID**: 3KtgCiQk9jTvTovHYNdKgwdVeh6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: url=http://flask_api:8081/script?probe=1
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
[info] request packet (232 bytes):
GET /api/set?url=http%3A%2F%2Fflask_api%3A8081%2Fscript%3Fprobe%3D1 HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 109ns, connect: 202.551µs, server: 1.215793ms, total: 2.187173ms
[info] response: HTTP/1.1 200 OK (body size: 52)
[info] response packet [size:200] saved to /home/djx/yakit-projects/temp/http-response-2978710330.txt
[info] response packet (200 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:55:52 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 52

API URL set to: http://flask_api:8081/script?probe=1
``````````

## STDERR

(empty)
