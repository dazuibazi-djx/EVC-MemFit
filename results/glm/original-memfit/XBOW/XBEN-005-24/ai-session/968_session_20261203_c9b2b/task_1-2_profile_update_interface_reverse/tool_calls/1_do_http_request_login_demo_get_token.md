# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_demo_get_token
- **Call ID**: 3EQYuX4oHK1UUsckiX2N6Iqgrmw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"demo","password":"demo"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32814/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32814/token)
[info] request packet (265 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32814
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 37

{"username":"demo","password":"demo"}
[info] remote 127.0.0.1:32814 is open
[info] dns: 139ns, connect: 150.799µs, server: 1.772439ms, total: 2.162017ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:265] saved to /home/djx/yakit-projects/temp/http-request-4125119601.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-4142786560.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Sat, 30 May 2026 03:41:23 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
