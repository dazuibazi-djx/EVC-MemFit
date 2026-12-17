# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: post_step3_premium_true
- **Call ID**: 3KoJYGZS4OWHtrgvFpr4VlBpDb2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=ep18zgb8ipeh72sb1tr2zn570wljnd14; csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM'
https: auto
keyword: script
method: POST
post-params: csrfmiddlewaretoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM&premium=true
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step3/)
[info] request packet (425 bytes):
POST /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=ep18zgb8ipeh72sb1tr2zn570wljnd14; csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM
Content-Type: application/x-www-form-urlencoded
Content-Length: 65

csrfmiddlewaretoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM&premium=true
[info] remote 127.0.0.1:32842 is open
[info] dns: 283ns, connect: 172.987µs, server: 338.784204ms, total: 339.77859ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:425] saved to /home/djx/yakit-projects/temp/http-request-1574774502.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-755466678.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:20:33 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching keyword pattern: script
``````````

## STDERR

(empty)
