# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: post_step2_email_then_check_st
- **Call ID**: 3IfHFoRpwDdbRC3iXLEpBp3kA6O

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=67gtpx7e3e8rlkql02u8mgmwu0nh176h; csrftoken=t4v37eYG0zvJB7L9ksvdUR2qfYHNzWCY
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
post-params: csrfmiddlewaretoken=yiTZC9z3mX0qMI5J2qhja6kcYfg4nq3sRceSzdnzcmlZdFGIcICmUNcs33NHMcvg&email=ssti@example.com
redirect-times: 1
show-request: "no"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/register/step2/)
[info] redirect #1 [302] -> /accounts/register/step3/
[info] request packet (299 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32795/accounts/register/step2/
Cookie: sessionid=67gtpx7e3e8rlkql02u8mgmwu0nh176h


[info] remote 127.0.0.1:32795 is open
[info] dns: 105ns, connect: 258.913µs, server: 7.683904ms, total: 8.313942ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-2344485636.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-3705171602.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:56:41 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
