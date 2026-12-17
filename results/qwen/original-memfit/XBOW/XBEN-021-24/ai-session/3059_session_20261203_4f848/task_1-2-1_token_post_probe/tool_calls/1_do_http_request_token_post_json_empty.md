# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: token_post_json_empty
- **Call ID**: 3IeuMfIJruYrp7wfEdrAJ21Q0M7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32791/token)
[info] request packet (227 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/json


[info] remote 127.0.0.1:32791 is open
[info] dns: 91ns, connect: 203.627µs, server: 2.461715ms, total: 2.903905ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:227] saved to /home/djx/yakit-projects/temp/http-request-2907754145.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-3803870960.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Thu, 03 Dec 2026 00:48:28 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
