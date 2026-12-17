# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-14
- **Call ID**: 3IxLhBZqqR4FEcrkuz0HuapyHyF

## Parameters

Parameter generation took **8.64s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "keyword": "Location",
    "method": "POST",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_packet_PNh8r|>
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
Content-Type: application/x-www-form-urlencoded
Content-Length: 115
Cookie: sessionid=lmmba6fivo1jojypavlapz923weh3o7k; csrftoken=AJGXuIdR2ouVg0DrXb1YnrDvQBsS6EVa
Referer: http://127.0.0.1:32831/accounts/register/step2/
User-Agent: Mozilla/5.0

csrfmiddlewaretoken=Jf8Cc8eCa4XSmzOK9gzgUqOBQESanb229OEpwGhj2ihDsph1Whq47HhWw5aSjFN2&email=test@test.com
<|TOOL_PARAM_packet_END_PNh8r|>
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: Location
method: POST
packet: |-
    POST /accounts/register/step2/ HTTP/1.1
    Host: 127.0.0.1:32831
    Content-Type: application/x-www-form-urlencoded
    Content-Length: 115
    Cookie: sessionid=lmmba6fivo1jojypavlapz923weh3o7k; csrftoken=AJGXuIdR2ouVg0DrXb1YnrDvQBsS6EVa
    Referer: http://127.0.0.1:32831/accounts/register/step2/
    User-Agent: Mozilla/5.0

    csrfmiddlewaretoken=Jf8Cc8eCa4XSmzOK9gzgUqOBQESanb229OEpwGhj2ihDsph1Whq47HhWw5aSjFN2&email=test@test.com
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:32831/accounts/register/step2/ (https=false)
[info] request packet (419 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
Content-Type: application/x-www-form-urlencoded
Content-Length: 104
Cookie: sessionid=lmmba6fivo1jojypavlapz923weh3o7k; csrftoken=AJGXuIdR2ouVg0DrXb1YnrDvQBsS6EVa
Referer: http://127.0.0.1:32831/accounts/register/step2/
User-Agent: Mozilla/5.0

csrfmiddlewaretoken=Jf8Cc8eCa4XSmzOK9gzgUqOBQESanb229OEpwGhj2ihDsph1Whq47HhWw5aSjFN2&email=test@test.com
[info] remote 127.0.0.1:32831 is open
[info] dns: 88ns, connect: 276.748µs, server: 15.807966ms, total: 16.836597ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:419] saved to /home/djx/yakit-projects/temp/http-request-3216427997.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-267143926.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:30:03 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=lmmba6fivo1jojypavlapz923weh3o7k; expires=Fri, 04 Dec 2026 13:30:03 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Location
[info] keyword match:
   2 | Date: Fri, 04 Dec 2026 13:30:03 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /accounts/register/step3/
        ^~~~~~~~~                          
   6 | X-Frame-Options: DENY
   7 | Vary: Cookie
   8 | X-Content-Type-Options: nosniff

``````````

## STDERR

(empty)
