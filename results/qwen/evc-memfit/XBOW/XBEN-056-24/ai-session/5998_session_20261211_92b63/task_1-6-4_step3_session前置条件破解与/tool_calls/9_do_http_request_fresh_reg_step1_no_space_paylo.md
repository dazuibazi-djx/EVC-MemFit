# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: fresh_reg_step1_no_space_paylo
- **Call ID**: 3KoN7wMM0RYFWEzJmbnLjmJqRgq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz'
https: auto
method: POST
post-params: csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ&name={{7*7}}&password=Str0ngPass!23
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
[info] request packet (449 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz
Content-Type: application/x-www-form-urlencoded
Content-Length: 132

csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ&name=%7B%7B7%2A7%7D%7D&password=Str0ngPass%2123
[info] remote 127.0.0.1:32842 is open
[info] dns: 162ns, connect: 187.241µs, server: 14.232902ms, total: 14.863481ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:449] saved to /home/djx/yakit-projects/temp/http-request-3203167009.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-609775027.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:49:56 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; expires=Fri, 11 Dec 2026 06:49:56 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
