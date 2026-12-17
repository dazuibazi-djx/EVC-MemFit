# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_company_routes
- **Call ID**: 3KVJaJnbZzdITQuBwZJIyKZSHLj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/company/1/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32790/company/1/profile)
[info] request packet (187 bytes):
GET /company/1/profile HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32790 is open
[info] dns: 93ns, connect: 231.845µs, server: 1.497591ms, total: 1.991449ms
[info] response: HTTP/1.1 404 Not Found (body size: 22)
[info] request packet [size:187] saved to /home/djx/yakit-projects/temp/http-request-3612047413.txt
[info] response packet [size:154] saved to /home/djx/yakit-projects/temp/http-response-3757495930.txt
[info] response packet (154 bytes):
HTTP/1.1 404 Not Found
date: Mon, 07 Dec 2026 12:54:22 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}
``````````

## STDERR

(empty)
