# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: login_ssti7x7_check_premium
- **Call ID**: 3KoNbqLVyjKgnhYNEkw1vFZ8eHb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz'
https: auto
method: POST
post-params: csrfmiddlewaretoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz&username=ssti7x7@example.com&password=Str0ngPass!23
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/login/)
[info] request packet (460 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz
Content-Type: application/x-www-form-urlencoded
Content-Length: 108

csrfmiddlewaretoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz&username=ssti7x7%40example.com&password=Str0ngPass%2123
[info] remote 127.0.0.1:32842 is open
[info] dns: 186ns, connect: 269.618µs, server: 659.820991ms, total: 661.576687ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-463867232.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:53:56 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=mL2ldVRKo2T2KU3HXGrx6CV531G9xu9k; expires=Sat, 16 Oct 2027 06:53:56 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=r34tugrru4hl6qpjgbnifi5b9jj585fu; expires=Fri, 11 Dec 2026 06:53:56 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
