# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3KVK8nXyI9QfF2jOvduPDJeTuLv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=demo&password=demo
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/token)
[info] redirect #1 [303] -> /company/1/jobs
[info] request packet (218 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32790/token


[info] remote 127.0.0.1:32790 is open
[info] dns: 216ns, connect: 281.914µs, server: 2.359565ms, total: 3.115631ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] request packet [size:218] saved to /home/djx/yakit-projects/temp/http-request-314697814.txt
[info] response packet [size:191] saved to /home/djx/yakit-projects/temp/http-response-2736914219.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-3310898042.txt
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Mon, 07 Dec 2026 12:58:58 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}
``````````

## STDERR

(empty)
