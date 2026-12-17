# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: api_get_check_ssrf
- **Call ID**: 3JOG0B1VOwTqYyVi9ocTOzHNCgC

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32769/api/get
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32769/api/get)
[info] request packet (177 bytes):
GET /api/get HTTP/1.1
Host: 127.0.0.1:32769
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32769 is open
[info] dns: 147ns, connect: 199.578µs, server: 1.04215ms, total: 1.51705ms
[info] response: HTTP/1.1 200 OK (body size: 27)
[info] response packet [size:175] saved to /home/djx/yakit-projects/temp/http-response-2926845879.txt
[info] response packet (175 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:07:56 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 27

http://127.0.0.1:32769/name
``````````

## STDERR

(empty)
