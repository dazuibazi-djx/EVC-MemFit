# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-14
- **Identifier**: get_step3_check_autoescape
- **Call ID**: 3IxLbdMPpk92X6Ki0xA6fjF47G1

## Parameters

Parameter generation took **10.19s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_step3_check_autoescape",
  "params": {
    "https": "auto",
    "method": "GET",
    "url": "http://127.0.0.1:32831/accounts/register/step3/",
    "redirect-times": 0,
    "timeout": 10,
    "regexp-match": "script|Hello|onerror|&lt;|302",
    "show-request": "no"
  },
  "call_expectations": "~2s, if 200 check if script tag contains raw <img> or escaped &lt;img&gt; (autoescape OFF vs ON); if 302 to step1 then wizard state not advanced or validator rejected"
}
```

<|TOOL_PARAM_headers_IbJdI|>
Cookie: sessionid=lmmba6fivo1jojypavlapz923weh3o7k; csrftoken=AJGXuIdR2ouVg0DrXb1YnrDvQBsS6EVa
<|TOOL_PARAM_headers_END_IbJdI|>
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=lmmba6fivo1jojypavlapz923weh3o7k; csrftoken=AJGXuIdR2ouVg0DrXb1YnrDvQBsS6EVa'
https: auto
method: GET
redirect-times: 0
regexp-match: script|Hello|onerror|&lt;|302
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/accounts/register/step3/)
[info] request packet (290 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=lmmba6fivo1jojypavlapz923weh3o7k; csrftoken=AJGXuIdR2ouVg0DrXb1YnrDvQBsS6EVa


[info] remote 127.0.0.1:32831 is open
[info] dns: 139ns, connect: 228.624µs, server: 9.244481ms, total: 10.283113ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-462080163.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:29:21 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching regexp pattern: script|Hello|onerror|&lt;|302
[info] regexp match:
   1 > HTTP/1.1 302 Found
                 ^~~~     
   2 | Date: Fri, 04 Dec 2026 13:29:21 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8

``````````

## STDERR

(empty)
