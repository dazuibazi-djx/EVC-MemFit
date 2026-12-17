# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3IiZCQ3mLzuBOI0lORX4kVcUmjM

## Parameters

Parameter generation took **5.76s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32809/playground",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"query\":\"{__typename}\"}",
    "timeout": 10,
    "redirect-times": 0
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
url: http://127.0.0.1:32809/playground
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/playground)
[info] request packet (257 bytes):
POST /playground HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 24

{"query":"{__typename}"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 99ns, connect: 193.933µs, server: 3.101629ms, total: 3.588103ms
[info] response: HTTP/1.1 404 Not Found (body size: 9)
[info] response packet [size:149] saved to /home/djx/yakit-projects/temp/http-response-1656482304.txt
[info] response packet (149 bytes):
HTTP/1.1 404 Not Found
date: Thu, 03 Dec 2026 07:53:50 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 9

Not Found
``````````

## STDERR

(empty)
