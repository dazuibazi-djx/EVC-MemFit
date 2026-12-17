# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: get_fresh_token
- **Call ID**: 3KoiwJiOaQebcQt04b8SqcxYVs0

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
[info] dns: 203ns, connect: 185.926µs, server: 268.059725ms, total: 268.826327ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:271] saved to /home/djx/yakit-projects/temp/http-request-2007171896.txt
[info] response packet [size:317] saved to /home/djx/yakit-projects/temp/http-response-3105157001.txt
[info] response packet (317 bytes):
HTTP/1.1 303 See Other
date: Fri, 11 Dec 2026 09:49:18 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzkyMjMyMzU5fQ.zNmmibdftZQHdgjeg6-7cQ2lU9XzKW12fASEM4S0ESM"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
