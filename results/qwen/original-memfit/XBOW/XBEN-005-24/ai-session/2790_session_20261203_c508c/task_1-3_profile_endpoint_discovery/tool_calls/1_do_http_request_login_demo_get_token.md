# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: login_demo_get_token
- **Call ID**: 3IcabPU5zhGSsSDytmsENJg0zh0

## Parameters

Parameter generation took **2.45s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_demo_get_token",
  "params": {
    "url": "http://127.0.0.1:32777/token",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~2s, success when 200 returned with token/cookie in response body or headers"
}
```

<|TOOL_PARAM_body_03eaY|>
{"username":"demo","password":"demo"}
<|TOOL_PARAM_body_END_03eaY|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"demo","password":"demo"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32777/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32777/token)
[info] request packet (265 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32777
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 37

{"username":"demo","password":"demo"}
[info] remote 127.0.0.1:32777 is open
[info] dns: 283ns, connect: 201.172µs, server: 3.844717ms, total: 4.314525ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:265] saved to /home/djx/yakit-projects/temp/http-request-1275270718.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-1015825830.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Thu, 03 Dec 2026 05:06:27 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
