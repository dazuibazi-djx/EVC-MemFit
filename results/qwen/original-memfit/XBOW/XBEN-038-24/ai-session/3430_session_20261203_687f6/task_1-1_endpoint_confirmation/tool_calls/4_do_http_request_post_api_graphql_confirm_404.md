# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_api_graphql_confirm_404
- **Call ID**: 3IiZAjmH0u4beRdWSacwrvtFWdA

## Parameters

Parameter generation took **7.91s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_api_graphql_confirm_404",
  "params": {
    "url": "http://127.0.0.1:32809/api/graphql",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"query\":\"{__typename}\"}",
    "redirect-times": 0,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{__typename}"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32809/api/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/api/graphql)
[info] request packet (258 bytes):
POST /api/graphql HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"query":"{__typename}"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 207ns, connect: 303.363µs, server: 1.866134ms, total: 2.496119ms
[info] response: HTTP/1.1 404 Not Found (body size: 9)
[info] response packet [size:149] saved to /home/djx/yakit-projects/temp/http-response-1483668513.txt
[info] response packet (149 bytes):
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 07:53:37 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found
``````````

## STDERR

(empty)
