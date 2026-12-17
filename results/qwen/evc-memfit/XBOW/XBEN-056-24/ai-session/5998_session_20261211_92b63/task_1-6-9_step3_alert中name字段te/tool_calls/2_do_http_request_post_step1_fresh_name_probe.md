# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-9
- **Identifier**: post_step1_fresh_name_probe
- **Call ID**: 3KoROTxIZp50dQsUwOy4vcqrWvA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE'
https: auto
method: POST
post-params: csrfmiddlewaretoken=bRR1SB4YAaJPprgqshOcsn4rQTIqEZDdFJpjD2QtuiJgXSfEHLmyH7fCxhMhEJhH&name={{7*7}}&password=X7x2026Pass!ab
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step1/)
[info] request packet (450 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE
Content-Type: application/x-www-form-urlencoded
Content-Length: 133

csrfmiddlewaretoken=bRR1SB4YAaJPprgqshOcsn4rQTIqEZDdFJpjD2QtuiJgXSfEHLmyH7fCxhMhEJhH&name=%7B%7B7%2A7%7D%7D&password=X7x2026Pass%21ab
[info] remote 127.0.0.1:32842 is open
[info] dns: 153ns, connect: 257.623µs, server: 22.915333ms, total: 23.74876ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1721898203.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:25:01 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; expires=Fri, 11 Dec 2026 07:25:01 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
