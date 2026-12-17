# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: ssti_post_body_probe
- **Call ID**: 3IwukWZPEZTjTVpQZjx46PvW3TM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: POST
post-params: name={{7*7}}
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32828/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32828/)
[info] request packet (262 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 22
Content-Type: application/x-www-form-urlencoded

name=%7B%7B7%2A7%7D%7D
[info] remote 127.0.0.1:32828 is open
[info] dns: 103ns, connect: 243.421µs, server: 2.379292ms, total: 3.041052ms
[info] response: HTTP/1.1 405 Method Not Allowed (body size: 31)
[info] request packet [size:262] saved to /home/djx/yakit-projects/temp/http-request-2324405733.txt
[info] response packet [size:184] saved to /home/djx/yakit-projects/temp/http-response-2376300483.txt
[info] response packet (184 bytes):
HTTP/1.1 405 Method Not Allowed
date: Fri, 04 Dec 2026 09:48:15 GMT
server: uvicorn
allow: GET
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
