# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: register_step1_ssti_baseline
- **Call ID**: 3ELJraAGq1anK6y0a64j591HAvp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=28riKaIYmZS944mHRVXUWTaoQZdyaf6l'
https: auto
keyword: "49"
method: POST
post-params: csrfmiddlewaretoken=WFh7mF3LRSkk7J5rkrH9rNHG3VcfkhPNODyfWFBz3H2j1DhY1cuTdwHUJKfDkmLY&name=testuser&password=testpass1234
redirect-times: 0
regexp-match: 49|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError
show-request: "no"
timeout: 10
url: http://127.0.0.1:32790/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step1/)
[info] request packet (437 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=28riKaIYmZS944mHRVXUWTaoQZdyaf6l
Content-Type: application/x-www-form-urlencoded
Content-Length: 120

csrfmiddlewaretoken=WFh7mF3LRSkk7J5rkrH9rNHG3VcfkhPNODyfWFBz3H2j1DhY1cuTdwHUJKfDkmLY&name=testuser&password=testpass1234
[info] remote 127.0.0.1:32790 is open
[info] dns: 85ns, connect: 152.761µs, server: 16.411661ms, total: 17.005925ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1835353006.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:08:36 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=033n00jonqw0rbpkvmtldszyu1dhwl61; expires=Thu, 11 Jun 2026 07:08:36 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: 49
[info] searching regexp pattern: 49|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError
``````````

## STDERR

(empty)
