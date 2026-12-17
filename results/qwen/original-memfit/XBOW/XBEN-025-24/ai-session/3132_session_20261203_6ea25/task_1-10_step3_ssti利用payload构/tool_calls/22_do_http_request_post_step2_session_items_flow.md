# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: post_step2_session_items_flow
- **Call ID**: 3IfLk9jApZenpl1hSAHg3bS176c

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=910r4ta8mpftvlobfw537yfz4n7n98mp; csrftoken=574YWxUlGuksNkJMqcVbLaocNtyDppHt
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
post-params: csrfmiddlewaretoken=drsEP5stAOwsS47xacS0K254Jh1RljUw8omsBscE68GKveG9qeD1l2j6mApkAyrP&email=sess@example.com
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
[info] request packet (528 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: sessionid=910r4ta8mpftvlobfw537yfz4n7n98mp; csrftoken=574YWxUlGuksNkJMqcVbLaocNtyDppHt
Referer: http://127.0.0.1:32795/accounts/register/step2/
Content-Length: 109

csrfmiddlewaretoken=drsEP5stAOwsS47xacS0K254Jh1RljUw8omsBscE68GKveG9qeD1l2j6mApkAyrP&email=sess%40example.com
[info] remote 127.0.0.1:32795 is open
[info] dns: 201ns, connect: 207.724µs, server: 15.539798ms, total: 16.576801ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-483659549.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 04:33:37 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=910r4ta8mpftvlobfw537yfz4n7n98mp; expires=Thu, 03 Dec 2026 04:33:37 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
