# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-9
- **Identifier**: step3_fresh_session_full_flow
- **Call ID**: 3KoRkoH99I44L8JZAjsVaf6S5O0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE'
https: auto
method: POST
post-params: csrfmiddlewaretoken=JqlIKFm5vEJZNa4hn1tUb2WfPSPhyorodiT0v68ApMJqlB3vCv1gqM7qwgT8y85S&is_premium=on
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32842/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step3/)
[info] request packet (458 bytes):
POST /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE
Content-Type: application/x-www-form-urlencoded
Content-Length: 98

csrfmiddlewaretoken=JqlIKFm5vEJZNa4hn1tUb2WfPSPhyorodiT0v68ApMJqlB3vCv1gqM7qwgT8y85S&is_premium=on
[info] remote 127.0.0.1:32842 is open
[info] dns: 150ns, connect: 205.306µs, server: 336.990064ms, total: 337.955143ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:458] saved to /home/djx/yakit-projects/temp/http-request-3698529572.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-385215026.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:27:59 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
