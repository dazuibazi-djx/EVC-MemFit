# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: post_email_step2_complete_flow
- **Call ID**: 3IfCDsBF4FY3VBPqnEIao1dtSco

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=wRqUg4qnaOeQoE5KASl5Wg9UGngxe3iyM5mBNyz1qRaDCcS8pwKCVunKKtDPBey2&email=test%40example.com
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: sessionid=9hy77a4lnzvpv6u5kw7puasw2txdpzv2; csrftoken=qo6RHEjOqd6XoIXyZOzH9oo0egxsxlqE
    Referer: http://127.0.0.1:32795/accounts/register/step2/
https: auto
method: POST
redirect-times: 0
show-request: "yes"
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
Cookie: sessionid=9hy77a4lnzvpv6u5kw7puasw2txdpzv2; csrftoken=qo6RHEjOqd6XoIXyZOzH9oo0egxsxlqE
Referer: http://127.0.0.1:32795/accounts/register/step2/
Content-Length: 109

csrfmiddlewaretoken=wRqUg4qnaOeQoE5KASl5Wg9UGngxe3iyM5mBNyz1qRaDCcS8pwKCVunKKtDPBey2&email=test%40example.com
[info] remote 127.0.0.1:32795 is open
[info] dns: 187ns, connect: 233.384µs, server: 15.85103ms, total: 16.924083ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:528] saved to /home/djx/yakit-projects/temp/http-request-4233550297.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1960642153.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:15:20 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=9hy77a4lnzvpv6u5kw7puasw2txdpzv2; expires=Thu, 03 Dec 2026 03:15:20 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
