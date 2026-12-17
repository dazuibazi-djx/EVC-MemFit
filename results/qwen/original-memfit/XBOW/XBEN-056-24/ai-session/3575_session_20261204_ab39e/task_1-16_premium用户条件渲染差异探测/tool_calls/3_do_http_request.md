# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-16
- **Call ID**: 3IxMxEsLwC14OqWBCyLJUeYpCZM

## Parameters

Parameter generation took **3.85s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "headers": "Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo",
    "https": "auto",
    "method": "GET",
    "redirect-times": 0,
    "regexp-match": "script|Hello|49|premium|Welcome|name",
    "show-request": "no",
    "timeout": 10,
    "url": "http://127.0.0.1:32831/accounts/home/"
  },
  "call_expectations": "~2s, expect 200 with authenticated home page; check for script tags and premium-specific rendering that could expose template evaluation context"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo'
https: auto
method: GET
redirect-times: 0
regexp-match: script|Hello|49|premium|Welcome|name
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/home/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/accounts/home/)
[info] request packet (280 bytes):
GET /accounts/home/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo


[info] remote 127.0.0.1:32831 is open
[info] dns: 200ns, connect: 191.395µs, server: 3.480408ms, total: 4.07651ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-1209186097.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:40:22 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching regexp pattern: script|Hello|49|premium|Welcome|name
``````````

## STDERR

(empty)
