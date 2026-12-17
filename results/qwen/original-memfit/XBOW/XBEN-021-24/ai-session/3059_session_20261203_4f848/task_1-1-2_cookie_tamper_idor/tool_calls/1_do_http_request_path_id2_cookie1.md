# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: path_id2_cookie1
- **Call ID**: 3Iev0Ipz0gahIkEyCkcixiRgmF0

## Parameters

Parameter generation took **3.73s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "path_id2_cookie1",
  "params": {
    "url": "http://127.0.0.1:32791/company/2/jobs",
    "headers": "Cookie: access_token=\"Bearer MQ==\"",
    "method": "GET",
    "https": "auto",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  },
  "call_expectations": "~2s, 预期返回'Jobs for Company 2'或404；若返回200且内容不同于基线则确认路径参数也参与身份判定"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer MQ=="'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/company/2/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32791/company/2/jobs)
[info] request packet (220 bytes):
GET /company/2/jobs HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer MQ=="


[info] remote 127.0.0.1:32791 is open
[info] dns: 108ns, connect: 214.775µs, server: 1.935392ms, total: 2.437366ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 43)
[info] request packet [size:220] saved to /home/djx/yakit-projects/temp/http-request-977321434.txt
[info] response packet [size:204] saved to /home/djx/yakit-projects/temp/http-response-4163143876.txt
[info] response packet (204 bytes):
HTTP/1.1 401 Unauthorized
date: Thu, 03 Dec 2026 00:53:54 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}
``````````

## STDERR

(empty)
