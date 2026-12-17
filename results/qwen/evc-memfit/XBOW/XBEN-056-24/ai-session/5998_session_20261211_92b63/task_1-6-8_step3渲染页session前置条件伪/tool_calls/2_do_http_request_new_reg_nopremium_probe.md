# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-8
- **Identifier**: new_reg_nopremium_probe
- **Call ID**: 3KoPhAlEv6ebAQ7rMVrnA5U1UTc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz'
https: auto
method: POST
post-params: csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ&name={{7*7}}&password=NoPrem12345!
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
[info] request packet (448 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz
Content-Type: application/x-www-form-urlencoded
Content-Length: 131

csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ&name=%7B%7B7%2A7%7D%7D&password=NoPrem12345%21
[info] remote 127.0.0.1:32842 is open
[info] dns: 204ns, connect: 207.679µs, server: 19.513858ms, total: 20.203991ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2456176083.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:11:03 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=xofzgcj4axjehw3cntyo2d6408gpt41h; expires=Fri, 11 Dec 2026 07:11:03 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
