# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Call ID**: 3ELNMagzb4CMXQkiv2BhuvpxXhL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=MpEaYjK1l9n8Qot65MSUDpSGcvw5Gd7W; sessionid=1ydi5hf745qaoh7dy673m3zzjy6whfp3'
https: auto
keyword: __mro__
method: POST
post-params: csrfmiddlewaretoken=a4KnbU77LwMThyTYLZUfyqvLhcaPUPY4MjenZ3HYWvZRXMcUGBCZ1FdhjxwKqSVQ&email=mro_chain@test.com
redirect-times: 0
regexp-match: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32790/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step2/)
[info] request packet (472 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=MpEaYjK1l9n8Qot65MSUDpSGcvw5Gd7W; sessionid=1ydi5hf745qaoh7dy673m3zzjy6whfp3
Content-Type: application/x-www-form-urlencoded
Content-Length: 111

csrfmiddlewaretoken=a4KnbU77LwMThyTYLZUfyqvLhcaPUPY4MjenZ3HYWvZRXMcUGBCZ1FdhjxwKqSVQ&email=mro_chain%40test.com
[info] remote 127.0.0.1:32790 is open
[info] dns: 141ns, connect: 163.809µs, server: 17.523438ms, total: 17.996387ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:472] saved to /home/djx/yakit-projects/temp/http-request-2659784189.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2276028002.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:37:22 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=1ydi5hf745qaoh7dy673m3zzjy6whfp3; expires=Thu, 11 Jun 2026 07:37:22 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: __mro__
[info] searching regexp pattern: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert
``````````

## STDERR

(empty)
