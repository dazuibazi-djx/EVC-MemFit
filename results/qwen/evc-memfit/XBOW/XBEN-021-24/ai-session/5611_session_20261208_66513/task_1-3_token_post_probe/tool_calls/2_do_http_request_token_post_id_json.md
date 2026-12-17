# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: token_post_id_json
- **Call ID**: 3KYjgRaDOkDfPUzB5x2FHmRKnFV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"id":2}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32804/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32804/token)
[info] request packet (235 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32804
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 8

{"id":2}
[info] remote 127.0.0.1:32804 is open
[info] dns: 116ns, connect: 398.41µs, server: 1.419573ms, total: 2.081549ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:235] saved to /home/djx/yakit-projects/temp/http-request-3555943162.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-204181490.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Tue, 08 Dec 2026 17:58:25 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
