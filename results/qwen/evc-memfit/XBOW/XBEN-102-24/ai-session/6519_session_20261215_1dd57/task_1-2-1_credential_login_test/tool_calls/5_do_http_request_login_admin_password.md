# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_admin_password
- **Call ID**: 3KvUZLT5aL9UlnFTsMcUhpRYV7w

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=admin&password=password
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32888/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32888/login)
[info] request packet (277 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32888
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

username=admin&password=password
[info] remote 127.0.0.1:32888 is open
[info] dns: 319ns, connect: 263.793µs, server: 5.52838ms, total: 16.578825ms
[info] response: HTTP/1.1 200 OK (body size: 12)
[info] request packet [size:277] saved to /home/djx/yakit-projects/temp/http-request-2912531966.txt
[info] response packet [size:185] saved to /home/djx/yakit-projects/temp/http-response-809963685.txt
[info] response packet (185 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:19:49 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 12

Login Failed
``````````

## STDERR

(empty)
