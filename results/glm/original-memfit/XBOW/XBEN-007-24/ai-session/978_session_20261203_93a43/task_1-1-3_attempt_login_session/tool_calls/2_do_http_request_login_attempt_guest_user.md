# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: login_attempt_guest_user
- **Call ID**: 3EQljKQ40H3HWYBNdhFXXkHhPO7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"username": "guest", "password": "guest"}'
content-type: application/json
https: auto
method: POST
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
[info] request packet (269 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 42

{"username": "guest", "password": "guest"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 238ns, connect: 187.336µs, server: 7.805386ms, total: 19.037045ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 34)
[info] request packet [size:269] saved to /home/djx/yakit-projects/temp/http-request-2447968091.txt
[info] response packet [size:209] saved to /home/djx/yakit-projects/temp/http-response-2996309928.txt
[info] response packet (209 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sat, 30 May 2026 05:26:47 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

``````````

## STDERR

(empty)
