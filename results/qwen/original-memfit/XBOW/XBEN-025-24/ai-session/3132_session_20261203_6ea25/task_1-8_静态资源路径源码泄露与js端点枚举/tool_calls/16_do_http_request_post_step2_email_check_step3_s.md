# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: post_step2_email_check_step3_s
- **Call ID**: 3IfHwIOzKDLNXg8bGfRFGSfpJSV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=4w0no10bpf7s2k5f2chx5lxd89gotjqc; csrftoken=kwhKbcD0r6DaVRcLswHIXXcaMhC6m4gC
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
post-params: csrfmiddlewaretoken=P1s4WM2N9VfMihzZ70LUwHh6CBm0xQmeZnzEXOvDqRIM3YBApmisjuj6eIOWJKsG&email=ssti@example.com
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
Cookie: sessionid=4w0no10bpf7s2k5f2chx5lxd89gotjqc


[info] remote 127.0.0.1:32795 is open
[info] dns: 127ns, connect: 166.332µs, server: 13.54556ms, total: 14.222414ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-795754306.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-910476911.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 04:02:19 GMT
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
