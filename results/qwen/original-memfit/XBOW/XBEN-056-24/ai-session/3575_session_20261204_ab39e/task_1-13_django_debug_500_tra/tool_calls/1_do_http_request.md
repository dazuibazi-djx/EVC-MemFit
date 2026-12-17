# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-13
- **Call ID**: 3IxJQVZEXyiHjKbPt64vRNmWcya

## Parameters

Parameter generation took **8.91s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32831/accounts/home/",
    "method": "GET",
    "headers": "Cookie: sessionid=NOTVALIDBASE64!!!%00%00%00CORRUPTED; csrftoken=invalid",
    "timeout": 10,
    "redirect-times": 0,
    "keyword": "Traceback",
    "show-request": "yes"
  },
  "call_expectations": "~3s, success when Django-level 500 with Python traceback appears; if 302 or 200 then session backend is DB-based (no deserialization error possible)"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=NOTVALIDBASE64!!!%00%00%00CORRUPTED; csrftoken=invalid'
https: auto
keyword: Traceback
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/home/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/accounts/home/)
[info] request packet (258 bytes):
GET /accounts/home/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=NOTVALIDBASE64!!!%00%00%00CORRUPTED; csrftoken=invalid


[info] remote 127.0.0.1:32831 is open
[info] dns: 105ns, connect: 332.657µs, server: 4.718547ms, total: 6.281669ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:258] saved to /home/djx/yakit-projects/temp/http-request-3466799739.txt
[info] response packet [size:446] saved to /home/djx/yakit-projects/temp/http-response-3000335309.txt
[info] response packet (446 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:11:22 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=ANnI5O0yy4QGxGuwVcMIm2fFM8TzBUJ8; expires=Sun, 05 Sep 2027 13:11:22 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Traceback
``````````

## STDERR

(empty)
