# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: name_as_hostname_probe
- **Call ID**: 3KtgVgpP1DphSbv2htv1hSMMaS2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=flask_api:8081/script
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
[info] request packet (209 bytes):
GET /name/set?name=flask_api%3A8081%2Fscript HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 103ns, connect: 250.605µs, server: 1.03843ms, total: 1.703943ms
[info] response: HTTP/1.1 200 OK (body size: 38)
[info] response packet [size:186] saved to /home/djx/yakit-projects/temp/http-response-1723194249.txt
[info] response packet (186 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:58:23 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 38

Hostname set to: flask_api:8081/script
``````````

## STDERR

(empty)
