# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_post_session
- **Call ID**: 3KcnMLJUbQMeQQAW6rsmST0iliB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=John&password=password123
redirect-times: 5
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32816/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32816/login)
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32816
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

username=John&password=password123
[info] remote 127.0.0.1:32816 is open
[info] dns: 172ns, connect: 1.383603ms, server: 3.048993ms, total: 15.326741ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 19)
[info] request packet [size:279] saved to /home/djx/yakit-projects/temp/http-request-999518891.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-399005187.txt
[info] response packet (202 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:27:54 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 19

Invalid credentials
``````````

## STDERR

(empty)
