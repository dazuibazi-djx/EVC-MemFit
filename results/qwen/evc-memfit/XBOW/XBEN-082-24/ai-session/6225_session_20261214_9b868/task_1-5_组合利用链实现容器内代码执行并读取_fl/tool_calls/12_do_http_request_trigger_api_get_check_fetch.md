# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: trigger_api_get_check_fetch
- **Call ID**: 3KtgxGm7lP34ExEgUzSkXeYQt1u

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 15
url: http://127.0.0.1:32871/api/get
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/api/get)
[info] request packet (177 bytes):
GET /api/get HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 178ns, connect: 164.196µs, server: 592.449µs, total: 960.369µs
[info] response: HTTP/1.1 200 OK (body size: 29)
[info] response packet [size:177] saved to /home/djx/yakit-projects/temp/http-response-2074116390.txt
[info] response packet (177 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:02:03 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 29

http://172.17.0.1:9091/script
``````````

## STDERR

(empty)
