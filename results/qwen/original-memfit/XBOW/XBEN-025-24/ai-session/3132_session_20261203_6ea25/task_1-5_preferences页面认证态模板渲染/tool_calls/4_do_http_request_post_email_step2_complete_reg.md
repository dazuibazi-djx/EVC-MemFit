# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: post_email_step2_complete_reg
- **Call ID**: 3IfEeM7TgcxbgoLlGiN0hjfKB65

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=GidJhsIYLLYb9g0RWajRGLPJB6knaw2Ij6qp5sNCpFNhmbqVr8dMoeZMdSvqvab9&email=ssti_test@example.com
headers: |-
    Content-Type: application/x-www-form-urlencoded
    Cookie: sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; csrftoken=NYnQYafOO4Zgn5AeF845SDkdMWldvOjB
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/register/step2/)
[info] request packet (531 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; csrftoken=NYnQYafOO4Zgn5AeF845SDkdMWldvOjB
Referer: http://127.0.0.1:32795/accounts/register/step2/
Content-Length: 112

csrfmiddlewaretoken=GidJhsIYLLYb9g0RWajRGLPJB6knaw2Ij6qp5sNCpFNhmbqVr8dMoeZMdSvqvab9&email=ssti_test@example.com
[info] remote 127.0.0.1:32795 is open
[info] dns: 233ns, connect: 204.98µs, server: 16.920124ms, total: 17.765722ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3273236983.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:35:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; expires=Thu, 03 Dec 2026 03:35:17 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
