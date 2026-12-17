# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: post_step2_advance_to_step3
- **Call ID**: 3KoNK65Yj75JnL6464AYJyQZgnQ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz'
https: auto
method: POST
post-params: csrfmiddlewaretoken=qFb6v3gmOuk7YfeHTKGvtmjuReeXzGXgCTHeDTryABEK90WlIUnX0zZqGNbYuemF&email=ssti7x7@example.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step2/)
[info] request packet (473 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz
Content-Type: application/x-www-form-urlencoded
Content-Length: 112

csrfmiddlewaretoken=qFb6v3gmOuk7YfeHTKGvtmjuReeXzGXgCTHeDTryABEK90WlIUnX0zZqGNbYuemF&email=ssti7x7%40example.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 339ns, connect: 169.172µs, server: 16.421061ms, total: 17.279425ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2850175571.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:51:34 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; expires=Fri, 11 Dec 2026 06:51:34 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
