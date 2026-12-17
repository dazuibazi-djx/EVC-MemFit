# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: post_login_get_cookie
- **Call ID**: 3IeuCYWSt7VhEPKpakusBzL6mO8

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
url: http://127.0.0.1:32791/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32791/token)
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] remote 127.0.0.1:32791 is open
[info] dns: 235ns, connect: 201.801µs, server: 254.854644ms, total: 255.492318ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-256864378.txt
[info] response packet [size:198] saved to /home/djx/yakit-projects/temp/http-response-539316098.txt
[info] response packet (198 bytes):
HTTP/1.1 303 See Other
date: Thu, 03 Dec 2026 00:47:08 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer MQ=="; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
