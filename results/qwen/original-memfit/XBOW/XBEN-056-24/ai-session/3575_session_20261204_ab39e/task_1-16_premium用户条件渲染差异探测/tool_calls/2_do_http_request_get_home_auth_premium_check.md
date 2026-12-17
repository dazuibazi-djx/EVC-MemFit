# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-16
- **Identifier**: get_home_auth_premium_check
- **Call ID**: 3IxMxB659bDSerVRZ1gMqYFpKqf

## Parameters

Parameter generation took **3.18s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_home_auth_premium_check",
  "params": {
    "url": "http://127.0.0.1:32831/accounts/home/",
    "method": "GET",
    "headers": "Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo",
    "redirect-times": 0,
    "timeout": 10,
    "regexp-match": "script|premium|Hello|49|{{"
  },
  "call_expectations": "~3s, success when 200 response reveals whether premium users get script blocks or template-evaluated content; if identical to non-premium home then no differential rendering exists"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=wf46gprli3w42qi56sfjhgztkin1o4st; csrftoken=43PGjRJmQ9KKQ25MT0HGVRPvToGFklPo'
https: auto
method: GET
redirect-times: 0
regexp-match: script|premium|Hello|49|{{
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
[info] dns: 108ns, connect: 265.479µs, server: 3.47019ms, total: 4.443868ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-434316404.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:40:21 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching regexp pattern: script|premium|Hello|49|{{
``````````

## STDERR

(empty)
