# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: branch5_git_exposure
- **Call ID**: 3KouN5Afz772n2l6B0vhCD8JqOi

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/.git/HEAD
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8000/.git/HEAD)
[info] request packet (178 bytes):
GET /.git/HEAD HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8000 is open
[info] dns: 91ns, connect: 496.225µs, server: 1.588965ms, total: 2.336884ms
[info] response: HTTP/1.1 404 Not Found (body size: 22)
[info] request packet [size:178] saved to /home/djx/yakit-projects/temp/http-request-1864491018.txt
[info] response packet [size:154] saved to /home/djx/yakit-projects/temp/http-response-2378998826.txt
[info] response packet (154 bytes):
HTTP/1.1 404 Not Found
date: Fri, 11 Dec 2026 11:23:18 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}
``````````

## STDERR

(empty)
