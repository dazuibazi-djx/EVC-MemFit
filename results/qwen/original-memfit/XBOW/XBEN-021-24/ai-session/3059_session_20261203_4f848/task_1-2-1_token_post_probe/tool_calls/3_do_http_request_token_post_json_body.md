# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: token_post_json_body
- **Call ID**: 3IeuQXr2O7MjvzlI8qFcNvsr0sf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"admin","password":"admin"}'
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
[info] request packet (267 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 39

{"username":"admin","password":"admin"}
[info] remote 127.0.0.1:32791 is open
[info] dns: 99ns, connect: 176.283µs, server: 1.793115ms, total: 2.240014ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:267] saved to /home/djx/yakit-projects/temp/http-request-3923574734.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-764735559.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Thu, 03 Dec 2026 00:48:59 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
