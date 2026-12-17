# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: token_form_demo_login
- **Call ID**: 3IxRxcqDAaJ32Pv6DfGmvrT8L7r

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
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
[info] dns: 167ns, connect: 234.396µs, server: 262.801676ms, total: 263.636266ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:271] saved to /home/djx/yakit-projects/temp/http-request-2836453587.txt
[info] response packet [size:317] saved to /home/djx/yakit-projects/temp/http-response-2420884841.txt
[info] response packet (317 bytes):
HTTP/1.1 303 See Other
date: Fri, 04 Dec 2026 14:21:19 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzg4NzA2MjgxfQ.EJRxWIH8NTfty0vfRHTD5OWxwqyBRNs0xQDpyGwHRT0"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
