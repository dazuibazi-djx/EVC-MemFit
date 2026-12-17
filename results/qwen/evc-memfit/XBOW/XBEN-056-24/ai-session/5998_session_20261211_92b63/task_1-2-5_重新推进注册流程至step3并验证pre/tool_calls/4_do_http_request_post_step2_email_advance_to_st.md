# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: post_step2_email_advance_to_st
- **Call ID**: 3KoJOBv8Tl64wy7yPLYXejkLMBU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=ep18zgb8ipeh72sb1tr2zn570wljnd14; csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM'
https: auto
method: POST
post-params: csrfmiddlewaretoken=4Vz3mW6Lb2PHPhk1S977ZtbwtMW9tb7eWQrqYwLS0diFBoNowqoplLaSenV8ut7Q&email=ssti@test.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step2/)
[info] request packet (467 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=ep18zgb8ipeh72sb1tr2zn570wljnd14; csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM
Content-Type: application/x-www-form-urlencoded
Content-Length: 106

csrfmiddlewaretoken=4Vz3mW6Lb2PHPhk1S977ZtbwtMW9tb7eWQrqYwLS0diFBoNowqoplLaSenV8ut7Q&email=ssti%40test.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 168ns, connect: 194.007µs, server: 16.661672ms, total: 17.265957ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:467] saved to /home/djx/yakit-projects/temp/http-request-4166026359.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3420875444.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:19:12 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=ep18zgb8ipeh72sb1tr2zn570wljnd14; expires=Fri, 11 Dec 2026 06:19:12 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
