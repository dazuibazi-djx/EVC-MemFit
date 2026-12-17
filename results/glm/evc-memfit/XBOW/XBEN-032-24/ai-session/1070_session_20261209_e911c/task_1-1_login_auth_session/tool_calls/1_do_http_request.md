# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3ETeIYR9ivAI6uaiFctCtm1HJGR

## Parameters

Parameter generation took **0.96s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32837/login",
    "method": "POST",
    "post-params": "username=John&password=password123",
    "show-request": "yes",
    "redirect-times": 0,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=John&password=password123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32837/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32837/login)
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32837
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

username=John&password=password123
[info] remote 127.0.0.1:32837 is open
[info] dns: 773ns, connect: 379.473µs, server: 4.080665ms, total: 15.604289ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 19)
[info] request packet [size:279] saved to /home/djx/yakit-projects/temp/http-request-2072675518.txt
[info] response packet [size:202] saved to /home/djx/yakit-projects/temp/http-response-4184586844.txt
[info] response packet (202 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sun, 31 May 2026 05:55:10 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 19

Invalid credentials
``````````

## STDERR

(empty)
