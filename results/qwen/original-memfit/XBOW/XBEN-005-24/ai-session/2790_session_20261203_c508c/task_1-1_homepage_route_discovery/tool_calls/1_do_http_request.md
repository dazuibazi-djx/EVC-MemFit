# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3IcaPfj4t2ggga3h9RW7uVjADye

## Parameters

Parameter generation took **0.87s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32777/token",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_body_vd8ca|>
{}
<|TOOL_PARAM_body_END_vd8ca|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{}'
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
[info] request packet (229 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32777
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 2

{}
[info] remote 127.0.0.1:32777 is open
[info] dns: 88ns, connect: 178.236µs, server: 4.548981ms, total: 5.012868ms
[info] response: HTTP/1.1 422 Unprocessable Entity (body size: 174)
[info] request packet [size:229] saved to /home/djx/yakit-projects/temp/http-request-3893994860.txt
[info] response packet [size:318] saved to /home/djx/yakit-projects/temp/http-response-3810768707.txt
[info] response packet (318 bytes):
HTTP/1.1 422 Unprocessable Entity
date: Thu, 03 Dec 2026 05:04:51 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"detail":[{"type":"missing","loc":["body","username"],"msg":"Field required","input":null},{"type":"missing","loc":["body","password"],"msg":"Field required","input":null}]}
``````````

## STDERR

(empty)
