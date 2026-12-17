# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Call ID**: 3Ix7qVyd66ubOSdkkUBcSXFsvYY

## Parameters

Parameter generation took **3.76s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/accounts/login",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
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
url: http://127.0.0.1:32831/accounts/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/accounts/login)
[info] request packet (184 bytes):
GET /accounts/login HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32831 is open
[info] dns: 133ns, connect: 209.371µs, server: 14.500211ms, total: 15.638121ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:184] saved to /home/djx/yakit-projects/temp/http-request-2105130855.txt
[info] response packet [size:300] saved to /home/djx/yakit-projects/temp/http-response-1633869649.txt
[info] response packet (300 bytes):
HTTP/1.1 301 Moved Permanently
Date: Fri, 04 Dec 2026 11:36:06 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/login/
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Connection: close


``````````

## STDERR

(empty)
