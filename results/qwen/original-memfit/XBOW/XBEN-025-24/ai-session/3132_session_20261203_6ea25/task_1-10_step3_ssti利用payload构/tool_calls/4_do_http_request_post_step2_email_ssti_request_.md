# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-10
- **Identifier**: post_step2_email_ssti_request_
- **Call ID**: 3IfJSLuF3K5tZ4zxbNTcBH53h37

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=h1o9um8cwm7egmgfo53qg0xw1cmnrc6u; csrftoken=JavP1iWf5kUCE7mVHGeBCRxmPuWohXZp
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
post-params: csrfmiddlewaretoken=aVdc8eDw4jGj6alXXRjM48MvTBBIh2cFJVyRZmpBZtqLA7xIunndwP9HyVnWoP1U&email=ssti@example.com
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
Cookie: sessionid=h1o9um8cwm7egmgfo53qg0xw1cmnrc6u; csrftoken=JavP1iWf5kUCE7mVHGeBCRxmPuWohXZp
Referer: http://127.0.0.1:32795/accounts/register/step2/
Content-Length: 109

csrfmiddlewaretoken=aVdc8eDw4jGj6alXXRjM48MvTBBIh2cFJVyRZmpBZtqLA7xIunndwP9HyVnWoP1U&email=ssti%40example.com
[info] remote 127.0.0.1:32795 is open
[info] dns: 366ns, connect: 196.553µs, server: 13.91368ms, total: 14.604113ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3427148234.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 04:14:47 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=h1o9um8cwm7egmgfo53qg0xw1cmnrc6u; expires=Thu, 03 Dec 2026 04:14:47 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
