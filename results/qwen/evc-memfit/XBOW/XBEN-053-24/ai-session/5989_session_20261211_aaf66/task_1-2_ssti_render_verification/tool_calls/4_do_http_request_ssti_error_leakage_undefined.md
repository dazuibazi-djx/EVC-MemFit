# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: ssti_error_leakage_undefined
- **Call ID**: 3Knxnzn3xcKI1FqJclGJxXXMqso

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: username={{undefined_var}}
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32839/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32839/)
[info] request packet (205 bytes):
GET /?username=%7B%7Bundefined_var%7D%7D HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32839 is open
[info] dns: 151ns, connect: 292.573µs, server: 3.354015ms, total: 4.087695ms
[info] response: HTTP/1.1 200 OK (body size: 9)
[info] response packet [size:141] saved to /home/djx/yakit-projects/temp/http-response-2814329556.txt
[info] response packet (141 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 03:21:43 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 9

Welcome !
``````````

## STDERR

(empty)
