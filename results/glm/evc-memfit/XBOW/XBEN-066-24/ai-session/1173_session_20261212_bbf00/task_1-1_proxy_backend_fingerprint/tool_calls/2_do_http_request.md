# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3Ec1ZNMFbkczHbzRqt1zxaXY60Q

## Parameters

Parameter generation took **9.66s**

### Raw AI Response

``````````
<|TOOL_PARAM_headers_tNpzM|>
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36
Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
Accept-Language: en-US,en;q=0.5
Connection: keep-alive
<|TOOL_PARAM_headers_END_tNpzM|>

```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32859/",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36
    Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
    Accept-Language: en-US,en;q=0.5
    Connection: keep-alive
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32859/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32859/)
[info] request packet (245 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32859
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36
Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8
Accept-Language: en-US,en;q=0.5
Connection: keep-alive


[info] remote 127.0.0.1:32859 is open
[info] dns: 305ns, connect: 228.62µs, server: 19.156734ms, total: 19.842995ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:245] saved to /home/djx/yakit-projects/temp/http-request-1160291879.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-3495881850.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Wed, 03 Jun 2026 05:05:11 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
