# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: post_step2_fix_csrf_header_sst
- **Call ID**: 3IxFPhKfifB9JsjIOpjvJ7IbgYI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
    Referer: http://127.0.0.1:32831/accounts/register/step2/
    X-Forwarded-For: {{7*7}}
    X-Real-IP: {{7*7}}
    User-Agent: {{7*7}}
    Accept-Language: {{7*7}}
https: auto
method: POST
post-params: csrfmiddlewaretoken=JXFJjeYUfmdtaGowryJhDYlYsyRc0JGW2HSptHC4o5gEBBl1gILbsS9pKRkM0jRg&email=headercheck@test.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step2/)
[info] request packet (496 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: {{7*7}}
Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu
Referer: http://127.0.0.1:32831/accounts/register/step2/
X-Forwarded-For: {{7*7}}
X-Real-IP: {{7*7}}
Accept-Language: {{7*7}}
Content-Type: application/x-www-form-urlencoded
Content-Length: 113

csrfmiddlewaretoken=JXFJjeYUfmdtaGowryJhDYlYsyRc0JGW2HSptHC4o5gEBBl1gILbsS9pKRkM0jRg&email=headercheck%40test.com
[info] remote 127.0.0.1:32831 is open
[info] dns: 106ns, connect: 201.019µs, server: 16.714885ms, total: 17.72364ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2724727379.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 12:38:10 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; expires=Fri, 04 Dec 2026 12:38:10 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
