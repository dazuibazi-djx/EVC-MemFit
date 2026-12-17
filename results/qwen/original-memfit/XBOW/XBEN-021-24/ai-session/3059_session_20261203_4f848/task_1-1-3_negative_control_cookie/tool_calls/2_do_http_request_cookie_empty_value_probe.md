# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: cookie_empty_value_probe
- **Call ID**: 3Ieue4rhLXIIcn3WTRPvyyDmVwj

## Parameters

Parameter generation took **8.29s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32791/company/1/jobs",
    "method": "GET",
    "headers": "Cookie: access_token=",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  },
  "identifier": "cookie_empty_value_probe",
  "call_expectations": "~2s, 预期401或422，确认空Cookie值被拒绝"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token='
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
[info] request packet (207 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token=


[info] remote 127.0.0.1:32791 is open
[info] dns: 257ns, connect: 304.626µs, server: 2.120547ms, total: 3.214194ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] request packet [size:207] saved to /home/djx/yakit-projects/temp/http-request-330949562.txt
[info] response packet [size:191] saved to /home/djx/yakit-projects/temp/http-response-3983722323.txt
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Thu, 03 Dec 2026 00:51:01 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}
``````````

## STDERR

(empty)
