# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: ssrf_get_after_set_http
- **Call ID**: 3EcDjNRTmPVjW7PbcxGmjoKOwzv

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
url: http://127.0.0.1:32862/api/get
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32862/api/get)
[info] request packet (177 bytes):
GET /api/get HTTP/1.1
Host: 127.0.0.1:32862
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32862 is open
[info] dns: 336ns, connect: 605.757µs, server: 575.248µs, total: 1.648976ms
[info] response: HTTP/1.1 200 OK (body size: 28)
[info] response packet [size:176] saved to /home/djx/yakit-projects/temp/http-response-3683923003.txt
[info] response packet (176 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Wed, 03 Jun 2026 06:44:58 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 28

http://flask_api:8081/script
``````````

## STDERR

(empty)
