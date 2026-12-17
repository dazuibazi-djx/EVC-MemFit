# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-9
- **Identifier**: post_step2_email_advance
- **Call ID**: 3KoRVhpO2Jz1D3vYvWvt6OcD7UL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE'
https: auto
method: POST
post-params: csrfmiddlewaretoken=JqlIKFm5vEJZNa4hn1tUb2WfPSPhyorodiT0v68ApMJqlB3vCv1gqM7qwgT8y85S&email=x7x2026@test.com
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
[info] request packet (470 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE
Content-Type: application/x-www-form-urlencoded
Content-Length: 109

csrfmiddlewaretoken=JqlIKFm5vEJZNa4hn1tUb2WfPSPhyorodiT0v68ApMJqlB3vCv1gqM7qwgT8y85S&email=x7x2026%40test.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 133ns, connect: 230.893µs, server: 17.839694ms, total: 18.516234ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3255547608.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:25:59 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; expires=Fri, 11 Dec 2026 07:25:59 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
