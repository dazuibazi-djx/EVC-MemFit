# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: post_step2_unicode_session
- **Call ID**: 3IxDQu2Rwxsba83Pe2KZtqBbQlh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=kO43xW47vcCcW8jg2VKqR7I29015tBOfnOQoAx3z2GHToLnBnpBza1WJEPjfmHfi&email=test@ssti.local
headers: |-
    Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77; csrftoken=daWvdL9CHEfRCNevvE1jt4oRFZsk3gBd
    Referer: http://127.0.0.1:32831/accounts/register/step2/
    Content-Type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step2/)
[info] request packet (525 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77; csrftoken=daWvdL9CHEfRCNevvE1jt4oRFZsk3gBd
Referer: http://127.0.0.1:32831/accounts/register/step2/
Content-Type: application/x-www-form-urlencoded
Content-Length: 106

csrfmiddlewaretoken=kO43xW47vcCcW8jg2VKqR7I29015tBOfnOQoAx3z2GHToLnBnpBza1WJEPjfmHfi&email=test@ssti.local
[info] remote 127.0.0.1:32831 is open
[info] dns: 731ns, connect: 314.702µs, server: 19.715419ms, total: 20.708675ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:525] saved to /home/djx/yakit-projects/temp/http-request-2163988856.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2969970304.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 12:21:52 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=obs5tg3r782juadg33gci5hosl3t0f77; expires=Fri, 04 Dec 2026 12:21:52 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
