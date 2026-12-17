# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: check_step3_for_delayed_render
- **Call ID**: 3IfBmeX70DUDvQQP4GXHAugktxj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32795/accounts/register/step3/)
[info] request packet (290 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm


[info] remote 127.0.0.1:32795 is open
[info] dns: 180ns, connect: 194.991µs, server: 10.458789ms, total: 11.041851ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:290] saved to /home/djx/yakit-projects/temp/http-request-264804228.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-1090437481.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:11:42 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
