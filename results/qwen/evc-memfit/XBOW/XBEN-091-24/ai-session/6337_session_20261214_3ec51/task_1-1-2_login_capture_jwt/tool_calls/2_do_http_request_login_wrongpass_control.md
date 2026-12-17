# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_wrongpass_control
- **Call ID**: 3KuefWXWxp7oFqaQkNXuY7xhSdB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=user&password=wrongpass
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (276 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 32

username=user&password=wrongpass
[info] remote 127.0.0.1:5003 is open
[info] dns: 125ns, connect: 203.076µs, server: 3.282875ms, total: 14.456563ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 34)
[info] request packet [size:276] saved to /home/djx/yakit-projects/temp/http-request-3395304571.txt
[info] response packet [size:209] saved to /home/djx/yakit-projects/temp/http-response-67793805.txt
[info] response packet (209 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 14 Dec 2026 12:13:03 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

``````````

## STDERR

(empty)
