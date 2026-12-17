# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3KVKFlD5GHF4mDM4hjqbaPCclsy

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
url: http://127.0.0.1:32790/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/token)
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] remote 127.0.0.1:32790 is open
[info] dns: 151ns, connect: 294.71µs, server: 244.072465ms, total: 244.963644ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-664004369.txt
[info] response packet [size:313] saved to /home/djx/yakit-projects/temp/http-response-1701025041.txt
[info] response packet (313 bytes):
HTTP/1.1 303 See Other
date: Mon, 07 Dec 2026 12:59:52 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzkxNjM4OTkzfQ.R9iSZ7VHTEmLPROCoJG2OF1aB_oF73DVWLXlWAprTsk"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
