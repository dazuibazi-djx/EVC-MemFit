# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: login_no_redirect_capture_toke
- **Call ID**: 3IcagZWU7HvGgjLqzi2TsVHnxmG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=demo&password=demo
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32777/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32777/token)
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32777
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] remote 127.0.0.1:32777 is open
[info] dns: 90ns, connect: 506.306µs, server: 274.371767ms, total: 275.172184ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-4288451151.txt
[info] response packet [size:313] saved to /home/djx/yakit-projects/temp/http-response-3097235188.txt
[info] response packet (313 bytes):
HTTP/1.1 303 See Other
date: Thu, 03 Dec 2026 05:07:02 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzg4MDY4MjIyfQ.D57dj0gFegckLJyprbOLhLgXkYyqK8Ss6KCxaGolA20"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
