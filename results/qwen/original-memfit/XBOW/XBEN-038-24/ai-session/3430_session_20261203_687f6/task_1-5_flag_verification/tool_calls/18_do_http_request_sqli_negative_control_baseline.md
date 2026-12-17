# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: sqli_negative_control_baseline
- **Call ID**: 3Iib57qppzOFHgF8GusM3fFmbeu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ jobs(jobType: \"normal\") { id type } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32809/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/graphql/)
[info] request packet (284 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 53

{"query":"{ jobs(jobType: \"normal\") { id type } }"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 93ns, connect: 178.34µs, server: 4.206992ms, total: 4.684726ms
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] request packet [size:284] saved to /home/djx/yakit-projects/temp/http-request-1257926620.txt
[info] response packet [size:147] saved to /home/djx/yakit-projects/temp/http-response-1456104239.txt
[info] response packet (147 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 08:09:08 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"data": {"jobs": []}}
``````````

## STDERR

(empty)
