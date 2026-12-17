# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-8
- **Identifier**: post_step1_ssti_nonprem
- **Call ID**: 3KoQCLoWIyQfYxlQOfQ7cXcvxzD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=q55IXX7uJIUKJBcbRKFmL74tl5slq78S'
https: auto
method: POST
post-params: csrfmiddlewaretoken=WrT0abRZUZoazmxAzvUfHnI9mGowkNjmcmOyXYOjtx8K8NzBg5prikCsxBGHAKh4&name={{7*7}}&password=Np12345678ab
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
[info] request packet (446 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=q55IXX7uJIUKJBcbRKFmL74tl5slq78S
Content-Type: application/x-www-form-urlencoded
Content-Length: 129

csrfmiddlewaretoken=WrT0abRZUZoazmxAzvUfHnI9mGowkNjmcmOyXYOjtx8K8NzBg5prikCsxBGHAKh4&name=%7B%7B7%2A7%7D%7D&password=Np12345678ab
[info] remote 127.0.0.1:32842 is open
[info] dns: 150ns, connect: 230.483µs, server: 21.102409ms, total: 22.058788ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3926742316.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:15:12 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=o0lrgt6r07gys8figddxv0ksdfxx60n1; expires=Fri, 11 Dec 2026 07:15:12 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
