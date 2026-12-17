# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7-3
- **Identifier**: post_step1_pure_string_hello
- **Call ID**: 3KoUG3itB8Gv8CE2ICeEn9JSSvp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=SXhV0ERdwuM2y6EskOTX9xSu9xETV6lv'
https: auto
method: POST
post-params: csrfmiddlewaretoken=qU0Ftg7cCkDccjn4wTU5l1wUFNLnL4Zl8H7qjKOfYEf4AfRmGxDSkoeeEaf6w0aG&name=Hello&password=Np12345678ab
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
[info] request packet (434 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=SXhV0ERdwuM2y6EskOTX9xSu9xETV6lv
Content-Type: application/x-www-form-urlencoded
Content-Length: 117

csrfmiddlewaretoken=qU0Ftg7cCkDccjn4wTU5l1wUFNLnL4Zl8H7qjKOfYEf4AfRmGxDSkoeeEaf6w0aG&name=Hello&password=Np12345678ab
[info] remote 127.0.0.1:32842 is open
[info] dns: 272ns, connect: 217.15µs, server: 7.872423ms, total: 8.435507ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1596243585.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:48:34 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=qc7zi0550yyqxxcbs60gz3zp7itwo69t; expires=Fri, 11 Dec 2026 07:48:34 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
