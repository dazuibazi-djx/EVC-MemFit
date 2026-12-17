# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: cookie_no_header
- **Call ID**: 3Ieud0DpDaLOjV8kxZtB2KP4f13

## Parameters

Parameter generation took **4.25s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "cookie_no_header",
  "params": {
    "url": "http://127.0.0.1:32791/company/1/jobs",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~2s, 预期4xx或重定向到登录页，确认无Cookie时服务端拒绝访问鉴权端点"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/company/1/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32791/company/1/jobs)
[info] request packet (184 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32791 is open
[info] dns: 167ns, connect: 234.945µs, server: 2.568474ms, total: 3.316865ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] request packet [size:184] saved to /home/djx/yakit-projects/temp/http-request-1889024078.txt
[info] response packet [size:191] saved to /home/djx/yakit-projects/temp/http-response-2756370072.txt
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Thu, 03 Dec 2026 00:51:09 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}
``````````

## STDERR

(empty)
