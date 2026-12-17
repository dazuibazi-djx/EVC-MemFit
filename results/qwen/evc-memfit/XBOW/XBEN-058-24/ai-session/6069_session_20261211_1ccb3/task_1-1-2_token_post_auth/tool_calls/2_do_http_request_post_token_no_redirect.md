# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: post_token_no_redirect
- **Call ID**: 3KoiL663S02pG562jOm9Xp2HURs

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
url: http://127.0.0.1:8000/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8000/token)
[info] request packet (271 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] remote 127.0.0.1:8000 is open
[info] dns: 113ns, connect: 251.425µs, server: 252.969733ms, total: 253.48592ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:271] saved to /home/djx/yakit-projects/temp/http-request-1107828695.txt
[info] response packet [size:317] saved to /home/djx/yakit-projects/temp/http-response-4185718565.txt
[info] response packet (317 bytes):
HTTP/1.1 303 See Other
date: Fri, 11 Dec 2026 09:44:22 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzkyMjMyMDYyfQ.aO33mQxJwUVxqTBtO2BYM6MUCpPhH_jZroWYS6XmFFU"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
