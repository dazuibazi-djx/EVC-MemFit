# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Call ID**: 3Ieud2lPYEEjUjRe3y02bfRVYJD

## Parameters

Parameter generation took **3.56s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32791/company/1/jobs",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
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
[info] dns: 192ns, connect: 191.428µs, server: 4.240994ms, total: 4.872811ms
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] request packet [size:184] saved to /home/djx/yakit-projects/temp/http-request-1616388133.txt
[info] response packet [size:191] saved to /home/djx/yakit-projects/temp/http-response-1909122258.txt
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Thu, 03 Dec 2026 00:50:46 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}
``````````

## STDERR

(empty)
