# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3IeuSCW6FwHqi8ugNppokg7sRwz

## Parameters

Parameter generation took **7.25s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32791/token",
    "method": "POST",
    "post-params": "username=demo&password=demo",
    "headers": "Cookie: access_token=\"Bearer YWRtaW4=\"",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer YWRtaW4="'
https: auto
method: POST
post-params: username=demo&password=demo
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32791/token)
[info] request packet (312 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer YWRtaW4="
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] remote 127.0.0.1:32791 is open
[info] dns: 172ns, connect: 282.645µs, server: 271.676455ms, total: 272.540752ms
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:312] saved to /home/djx/yakit-projects/temp/http-request-4061297795.txt
[info] response packet [size:198] saved to /home/djx/yakit-projects/temp/http-response-2093392733.txt
[info] response packet (198 bytes):
HTTP/1.1 303 See Other
date: Thu, 03 Dec 2026 00:49:24 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer MQ=="; HttpOnly; Path=/; SameSite=lax
Content-Length: 0


``````````

## STDERR

(empty)
