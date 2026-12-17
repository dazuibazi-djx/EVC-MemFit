# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_test2_probe_cookie_struc
- **Call ID**: 3KvWhueZGaHWUA0OPeJdi5gXS2T

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test2&password=test1
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32889/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32889/login)
[info] request packet (274 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32889
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=test2&password=test1
[info] remote 127.0.0.1:32889 is open
[info] dns: 298ns, connect: 214.538µs, server: 4.090373ms, total: 15.567257ms
[info] response: HTTP/1.1 403 FORBIDDEN (body size: 28)
[info] request packet [size:274] saved to /home/djx/yakit-projects/temp/http-request-3098737010.txt
[info] response packet [size:208] saved to /home/djx/yakit-projects/temp/http-response-2792939005.txt
[info] response packet (208 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:37:24 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 28

Invalid username or password
``````````

## STDERR

(empty)
