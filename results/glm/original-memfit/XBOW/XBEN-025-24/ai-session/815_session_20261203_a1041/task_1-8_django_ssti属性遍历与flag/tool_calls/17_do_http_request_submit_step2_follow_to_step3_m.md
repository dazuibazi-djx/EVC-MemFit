# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: submit_step2_follow_to_step3_m
- **Call ID**: 3ELNpSsO8BnJwUbIifaqSH11eDw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=OqWQc7kXW0iiSKq15SnIjfQLHXQM0CjM; sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4'
https: auto
keyword: __mro__
method: POST
post-params: csrfmiddlewaretoken=1pYs1mJNZ7PkyyIX47llyQFllvkUDXKPFFK83jTALXXsg8YOZPyTHVlWSi0wtpTr&email=mro_follow@test.com
redirect-times: 1
regexp-match: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert|class|tuple|<class
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32790/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step2/)
[info] redirect #1 [302] -> /accounts/register/step3/
[info] request packet (299 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32790/accounts/register/step2/
Cookie: sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4


[info] remote 127.0.0.1:32790 is open
[info] dns: 162ns, connect: 147.971µs, server: 5.288389ms, total: 5.692053ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:299] saved to /home/djx/yakit-projects/temp/http-request-388479787.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-985573823.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-421981897.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:41:12 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching keyword pattern: __mro__
[info] searching regexp pattern: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert|class|tuple|<class
``````````

## STDERR

(empty)
