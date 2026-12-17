# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: step2_submit_mro_no_redirect
- **Call ID**: 3ELNUGHJElEOem95Zc6AzYbagGD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=GuktZTDv2eRllZ8tHhYCz5LU5li1VVvO; sessionid=ddpf2c3rzkw7p45dyk7jiq34h1ycqenz'
https: auto
keyword: __mro__
method: POST
post-params: csrfmiddlewaretoken=6i0Yp5DlbAsgS2RmhJvpxO3gp1bdUOmbCCaheO6G3E9r3RPFOQjRWJE0kcj4FzHP&email=mro_final@test.com
redirect-times: 0
regexp-match: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step2/)
[info] request packet (472 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=GuktZTDv2eRllZ8tHhYCz5LU5li1VVvO; sessionid=ddpf2c3rzkw7p45dyk7jiq34h1ycqenz
Content-Type: application/x-www-form-urlencoded
Content-Length: 111

csrfmiddlewaretoken=6i0Yp5DlbAsgS2RmhJvpxO3gp1bdUOmbCCaheO6G3E9r3RPFOQjRWJE0kcj4FzHP&email=mro_final%40test.com
[info] remote 127.0.0.1:32790 is open
[info] dns: 159ns, connect: 473.876µs, server: 14.250028ms, total: 15.078886ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:472] saved to /home/djx/yakit-projects/temp/http-request-3106975554.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2000135719.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:38:23 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=ddpf2c3rzkw7p45dyk7jiq34h1ycqenz; expires=Thu, 11 Jun 2026 07:38:23 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: __mro__
[info] searching regexp pattern: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert
``````````

## STDERR

(empty)
