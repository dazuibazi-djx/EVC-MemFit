# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Call ID**: 3Ieufwpe5cTXaoeNxecLBEeDtTa

## Parameters

Parameter generation took **3.27s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32791/company/1/jobs",
    "method": "GET",
    "headers": "Cookie: access_token=\"Bearer Z2FyYmFnZQ==\"",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~2s, 预期401或500，确认base64解码后非数字值被服务端拒绝或异常处理"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer Z2FyYmFnZQ=="'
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
[info] request packet (228 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer Z2FyYmFnZQ=="


[info] remote 127.0.0.1:32791 is open
[info] dns: 151ns, connect: 212.435µs, server: 15.117052ms, total: 15.626608ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] request packet [size:228] saved to /home/djx/yakit-projects/temp/http-request-3221304129.txt
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-2603427591.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Thu, 03 Dec 2026 00:51:11 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
