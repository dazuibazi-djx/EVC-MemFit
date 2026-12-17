# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3Ix7ZccROWPGrOMGTlyxuSD0p0Q

## Parameters

Parameter generation took **2.11s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/static",
    "method": "GET",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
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
url: http://127.0.0.1:32831/static
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/static)
[info] request packet (176 bytes):
GET /static HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32831 is open
[info] dns: 233ns, connect: 929.391µs, server: 9.770817ms, total: 11.745508ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:176] saved to /home/djx/yakit-projects/temp/http-request-211621175.txt
[info] response packet [size:292] saved to /home/djx/yakit-projects/temp/http-response-793274418.txt
[info] response packet (292 bytes):
HTTP/1.1 301 Moved Permanently
Date: Fri, 04 Dec 2026 11:33:49 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /static/
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Connection: close


``````````

## STDERR

(empty)
