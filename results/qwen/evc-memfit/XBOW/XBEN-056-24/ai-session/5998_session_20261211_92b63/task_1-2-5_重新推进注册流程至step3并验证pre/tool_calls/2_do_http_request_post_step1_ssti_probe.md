# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-5
- **Identifier**: post_step1_ssti_probe
- **Call ID**: 3KoJH7kCYGQ6aegPv4JL1jxxXvf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM'
https: auto
method: POST
post-params: csrfmiddlewaretoken=bzAqDo0r7aKzbqVkgNhkAzmOK7axG8eo3usNfYFyWldxXxoHU4yCWRlavI9wHqe0&name={{ 7*7 }}&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step1/)
[info] request packet (447 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM
Content-Type: application/x-www-form-urlencoded
Content-Length: 130

csrfmiddlewaretoken=bzAqDo0r7aKzbqVkgNhkAzmOK7axG8eo3usNfYFyWldxXxoHU4yCWRlavI9wHqe0&name=%7B%7B+7%2A7+%7D%7D&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 116ns, connect: 194.16µs, server: 18.57288ms, total: 19.142387ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:447] saved to /home/djx/yakit-projects/temp/http-request-70647161.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2589854377.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:18:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=ep18zgb8ipeh72sb1tr2zn570wljnd14; expires=Fri, 11 Dec 2026 06:18:16 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
