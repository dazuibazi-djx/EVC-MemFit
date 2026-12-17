# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Call ID**: 3JOFspmMLbozT5682qzsmOIpwav

## Parameters

Parameter generation took **2.89s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32769/name/get",
    "method": "GET",
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~3s, 确认 /name/get 端点是否存在及返回内容格式，判断是否有模板渲染或信息泄露"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32769/name/get
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32769/name/get)
[info] request packet (178 bytes):
GET /name/get HTTP/1.1
Host: 127.0.0.1:32769
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32769 is open
[info] dns: 90ns, connect: 213.332µs, server: 613.376µs, total: 1.107253ms
[info] response: HTTP/1.1 200 OK (body size: 16)
[info] request packet [size:178] saved to /home/djx/yakit-projects/temp/http-request-3109043610.txt
[info] response packet [size:164] saved to /home/djx/yakit-projects/temp/http-response-3307419494.txt
[info] response packet (164 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Fri, 04 Dec 2026 02:07:04 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 16

{{request.args}}
``````````

## STDERR

(empty)
