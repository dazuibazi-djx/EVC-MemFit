# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_graphql_slash
- **Call ID**: 3IiZ6b0fTfIHNct8Vasdj1AXq5r

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{__typename}"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32809/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/graphql/)
[info] request packet (255 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"query":"{__typename}"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 118ns, connect: 194.598µs, server: 4.162517ms, total: 4.593752ms
[info] response: HTTP/1.1 200 OK (body size: 33)
[info] response packet [size:158] saved to /home/djx/yakit-projects/temp/http-response-2326118649.txt
[info] response packet (158 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 07:52:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 33

{"data": {"__typename": "Query"}}
``````````

## STDERR

(empty)
