# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: post_step3_unicode_complete_re
- **Call ID**: 3IxDY5S1jPAOjCnomXO7OOJnm6K

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=LvHu5Lc8Sn7mdM6BXeSY5XrbYpEuRYrCOvtP8mbApRc3FpaWiIJ7oRFSteWEK4SF&is_premium=on
headers: |-
    Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77; csrftoken=daWvdL9CHEfRCNevvE1jt4oRFZsk3gBd
    Referer: http://127.0.0.1:32831/accounts/register/step3/
    Content-Type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step3/)
[info] request packet (516 bytes):
POST /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77; csrftoken=daWvdL9CHEfRCNevvE1jt4oRFZsk3gBd
Referer: http://127.0.0.1:32831/accounts/register/step3/
Content-Type: application/x-www-form-urlencoded
Content-Length: 98

csrfmiddlewaretoken=LvHu5Lc8Sn7mdM6BXeSY5XrbYpEuRYrCOvtP8mbApRc3FpaWiIJ7oRFSteWEK4SF&is_premium=on
[info] remote 127.0.0.1:32831 is open
[info] dns: 265ns, connect: 571.514µs, server: 350.826651ms, total: 352.260782ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:516] saved to /home/djx/yakit-projects/temp/http-request-3420242601.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-4136249530.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 12:22:51 GMT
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
