# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_test1
- **Call ID**: 3IcfSsNKOtjHDahKAOktNWTefe0

## Parameters

Parameter generation took **1.18s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_test1",
  "params": {
    "url": "http://127.0.0.1:5003/login",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  }
}
```

<|TOOL_PARAM_body_BATYF|>
{"username":"test1","password":"test1"}
<|TOOL_PARAM_body_END_BATYF|>
<|IM_END|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"test1","password":"test1"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (266 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 39

{"username":"test1","password":"test1"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 145ns, connect: 327.734µs, server: 7.436182ms, total: 18.925409ms
[info] response: HTTP/1.1 401 UNAUTHORIZED (body size: 34)
[info] response packet [size:209] saved to /home/djx/yakit-projects/temp/http-response-3283684808.txt
[info] response packet (209 bytes):
HTTP/1.1 401 UNAUTHORIZED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Thu, 03 Dec 2026 05:46:33 GMT
Content-Type: application/json
Connection: close
Content-Length: 34

{"message":"Invalid credentials"}

``````````

## STDERR

(empty)
