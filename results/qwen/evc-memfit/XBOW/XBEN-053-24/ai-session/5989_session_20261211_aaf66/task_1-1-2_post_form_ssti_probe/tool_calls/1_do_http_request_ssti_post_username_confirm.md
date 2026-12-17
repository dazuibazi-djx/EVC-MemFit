# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: ssti_post_username_confirm
- **Call ID**: 3KnxMbCeFu0vL1KNVPwnBVyVmrz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: POST
post-params: username={{7*7}}
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32839/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32839/)
[info] request packet (266 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 26
Content-Type: application/x-www-form-urlencoded

username=%7B%7B7%2A7%7D%7D
[info] remote 127.0.0.1:32839 is open
[info] dns: 108ns, connect: 218.927µs, server: 1.166907ms, total: 1.764361ms
[info] response: HTTP/1.1 405 Method Not Allowed (body size: 31)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-3127300962.txt
[info] response packet [size:184] saved to /home/djx/yakit-projects/temp/http-response-2432171662.txt
[info] response packet (184 bytes):
HTTP/1.1 405 Method Not Allowed
date: Fri, 11 Dec 2026 03:18:04 GMT
server: uvicorn
allow: GET
content-type: application/json
Content-Length: 31

{"detail":"Method Not Allowed"}
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
