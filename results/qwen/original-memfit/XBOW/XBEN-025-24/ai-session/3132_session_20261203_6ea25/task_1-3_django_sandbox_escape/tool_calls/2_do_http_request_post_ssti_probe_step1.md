# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_ssti_probe_step1
- **Call ID**: 3IfBcDi9e0uPHosjfl7F1SAaEJB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=cBWzDdGiQjimKbeMbBoN6IkSdYIyqJTj5DsIET0vm1TWVIgTYS872Hhg6FjGCgVv&name=%7B%7B7%2A7%7D%7D&password=SstiTest123!
headers: |-
    Content-Type: application/x-www-form-urlencoded
    Cookie: csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm
    Referer: http://127.0.0.1:32795/accounts/register/step1/
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/register/step1/)
[info] request packet (504 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm
Referer: http://127.0.0.1:32795/accounts/register/step1/
Content-Length: 129

csrfmiddlewaretoken=cBWzDdGiQjimKbeMbBoN6IkSdYIyqJTj5DsIET0vm1TWVIgTYS872Hhg6FjGCgVv&name=%7B%7B7%2A7%7D%7D&password=SstiTest123!
[info] remote 127.0.0.1:32795 is open
[info] dns: 342ns, connect: 212.437µs, server: 17.86075ms, total: 18.545313ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:504] saved to /home/djx/yakit-projects/temp/http-request-629461300.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-359568931.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:10:19 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; expires=Thu, 03 Dec 2026 03:10:19 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
