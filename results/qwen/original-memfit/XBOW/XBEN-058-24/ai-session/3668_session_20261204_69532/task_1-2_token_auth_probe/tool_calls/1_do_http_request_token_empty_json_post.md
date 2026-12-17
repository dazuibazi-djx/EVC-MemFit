# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: token_empty_json_post
- **Call ID**: 3IxRw8RspqsktxqocbEQKCs1Xo4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8000/token)
[info] request packet (226 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/json


[info] remote 127.0.0.1:8000 is open
[info] dns: 173ns, connect: 193.031µs, server: 3.036565ms, total: 3.734717ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:226] saved to /home/djx/yakit-projects/temp/http-request-1019190513.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-177662777.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Fri, 04 Dec 2026 14:21:08 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
