# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: register_step2_valid_email
- **Call ID**: 3Ko5RVR7etbf0uxj4Zq7DmCkwjZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=5Kz7JcmQNHbUUVKECGTftSPYguq6sZCf'
https: auto
method: POST
post-params: csrfmiddlewaretoken=71cB4ysBAma0zCYrQibjXSl4zLulvd6e2BByDAEhdTbKjnyViOUogA0SF5KhN2yj&email=test@example.com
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
[info] request packet (470 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=5Kz7JcmQNHbUUVKECGTftSPYguq6sZCf
Content-Type: application/x-www-form-urlencoded
Content-Length: 109

csrfmiddlewaretoken=71cB4ysBAma0zCYrQibjXSl4zLulvd6e2BByDAEhdTbKjnyViOUogA0SF5KhN2yj&email=test%40example.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 197ns, connect: 256.028µs, server: 25.770027ms, total: 27.094586ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:470] saved to /home/djx/yakit-projects/temp/http-request-2844878434.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-210002919.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 04:24:31 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; expires=Fri, 11 Dec 2026 04:24:31 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
