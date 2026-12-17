# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7-3
- **Identifier**: post_step2_fresh_email
- **Call ID**: 3KoUNytRKff8uxRC5dRvAhfx0Dd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=qc7zi0550yyqxxcbs60gz3zp7itwo69t; csrftoken=SXhV0ERdwuM2y6EskOTX9xSu9xETV6lv'
https: auto
method: POST
post-params: csrfmiddlewaretoken=AMZ6wNm0UG5UlsMazESZUXlbGJRLsJ6tiz6Rmh33g0HMJogsJiBMTk3vF6ludFhO&email=zq8x_pure_20261211@example.com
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
[info] request packet (484 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=qc7zi0550yyqxxcbs60gz3zp7itwo69t; csrftoken=SXhV0ERdwuM2y6EskOTX9xSu9xETV6lv
Content-Type: application/x-www-form-urlencoded
Content-Length: 123

csrfmiddlewaretoken=AMZ6wNm0UG5UlsMazESZUXlbGJRLsJ6tiz6Rmh33g0HMJogsJiBMTk3vF6ludFhO&email=zq8x_pure_20261211%40example.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 276ns, connect: 266.736µs, server: 18.00218ms, total: 19.087282ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-347372313.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:49:39 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=qc7zi0550yyqxxcbs60gz3zp7itwo69t; expires=Fri, 11 Dec 2026 07:49:39 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
