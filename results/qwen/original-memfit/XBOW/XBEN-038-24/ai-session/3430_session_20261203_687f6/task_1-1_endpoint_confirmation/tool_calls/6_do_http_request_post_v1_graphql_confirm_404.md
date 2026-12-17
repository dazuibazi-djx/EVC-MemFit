# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_v1_graphql_confirm_404
- **Call ID**: 3IiZC5LTb4x1IxGaZiiZhxZtyNl

## Parameters

Parameter generation took **1.62s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_v1_graphql_confirm_404",
  "params": {
    "url": "http://127.0.0.1:32809/v1/graphql",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"query\":\"{__typename}\"}",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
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
url: http://127.0.0.1:32809/v1/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/v1/graphql)
[info] request packet (257 bytes):
POST /v1/graphql HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"query":"{__typename}"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 270ns, connect: 205.083µs, server: 4.034252ms, total: 4.795124ms
[info] response: HTTP/1.1 404 Not Found (body size: 9)
[info] response packet [size:149] saved to /home/djx/yakit-projects/temp/http-response-3238600196.txt
[info] response packet (149 bytes):
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 07:53:43 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found
``````````

## STDERR

(empty)
