# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_login_get_jwt
- **Call ID**: 3JUTN07TJlgMkcWCiUX9mtyEpYl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=user&password=user
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] redirect #1 [302] -> /profile
[info] request packet (306 bytes):
GET /profile HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:5003/login
Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.


[info] remote 127.0.0.1:5003 is open
[info] dns: 385ns, connect: 334.361µs, server: 3.141202ms, total: 14.584221ms
[info] response: HTTP/1.1 200 OK (body size: 13)
[info] request packet [size:306] saved to /home/djx/yakit-projects/temp/http-request-282315623.txt
[info] response packet [size:186] saved to /home/djx/yakit-projects/temp/http-response-4163363961.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2876593765.txt
[info] response packet (186 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:56:42 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 13

<h1>USER</h1>
``````````

## STDERR

(empty)
