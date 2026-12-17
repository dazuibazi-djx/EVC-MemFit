# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: ssti_path_param_probe
- **Call ID**: 3KnxYYQnWSK95rpfF7HjdsKC81S

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32839/%7B%7B7*7%7D%7D
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32839/%7B%7B7*7%7D%7D)
[info] request packet (185 bytes):
GET /%7B%7B7*7%7D%7D HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32839 is open
[info] dns: 174ns, connect: 384.079µs, server: 1.467821ms, total: 2.14953ms
[info] response: HTTP/1.1 404 Not Found (body size: 22)
[info] response packet [size:154] saved to /home/djx/yakit-projects/temp/http-response-816383549.txt
[info] response packet (154 bytes):
HTTP/1.1 404 Not Found
date: Fri, 11 Dec 2026 03:19:41 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
