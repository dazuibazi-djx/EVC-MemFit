# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_email_step2_django_syntax
- **Call ID**: 3IfBkCN47cpiFwLjkBzwOb4XCCw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=9a5TLKXm1atNsqljg0zJnIyVA2u6Gvrj2cB2MqhzxS4nDXnq3hj3jHvjtJ5eS2tv&email=test%40example.com
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
redirect-times: 0
show-request: "yes"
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
Cookie: sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm
Referer: http://127.0.0.1:32795/accounts/register/step2/
Content-Length: 109

csrfmiddlewaretoken=9a5TLKXm1atNsqljg0zJnIyVA2u6Gvrj2cB2MqhzxS4nDXnq3hj3jHvjtJ5eS2tv&email=test%40example.com
[info] remote 127.0.0.1:32795 is open
[info] dns: 201ns, connect: 218.563µs, server: 25.102716ms, total: 25.889352ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:528] saved to /home/djx/yakit-projects/temp/http-request-2699929254.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-128396822.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:11:23 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; expires=Thu, 03 Dec 2026 03:11:23 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
