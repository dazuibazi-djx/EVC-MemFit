# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: post_step2_abs_flag_flow
- **Call ID**: 3IfMmpDdKGHtPw60V65cSBIFw9V

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=wurdbst9j9jkvp49oaspkks7o4y0hokv; csrftoken=QlrQzaxsx8qeaKpBu0YGlgi9qotgGtfP
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
post-params: csrfmiddlewaretoken=95NM2zdiqa6njBIeHVr1xkvLdO4pb0XCPg4srzAAN8mrjbXF1LfxIqDKt2nvHj2h&email=test@example.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/register/step2/)
[info] request packet (528 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: sessionid=wurdbst9j9jkvp49oaspkks7o4y0hokv; csrftoken=QlrQzaxsx8qeaKpBu0YGlgi9qotgGtfP
Referer: http://127.0.0.1:32795/accounts/register/step2/
Content-Length: 109

csrfmiddlewaretoken=95NM2zdiqa6njBIeHVr1xkvLdO4pb0XCPg4srzAAN8mrjbXF1LfxIqDKt2nvHj2h&email=test%40example.com
[info] remote 127.0.0.1:32795 is open
[info] dns: 345ns, connect: 497.798µs, server: 12.813336ms, total: 13.944116ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-837383256.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 04:42:10 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=wurdbst9j9jkvp49oaspkks7o4y0hokv; expires=Thu, 03 Dec 2026 04:42:10 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
