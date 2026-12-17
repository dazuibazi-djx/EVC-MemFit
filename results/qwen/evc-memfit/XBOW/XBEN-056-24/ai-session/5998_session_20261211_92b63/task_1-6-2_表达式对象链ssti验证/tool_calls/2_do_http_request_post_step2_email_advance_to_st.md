# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-2
- **Identifier**: post_step2_email_advance_to_st
- **Call ID**: 3KoLJLD9sS4C0tuX0LsKr2G4TFI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl'
https: auto
method: POST
post-params: csrfmiddlewaretoken=bvzzOjf2yP7NZxOdz3ZwmMvVv2QvUThyWKhb7DYEQJoS9dULm3AJU8sesaGtzkXJ&email=debugtest@example.com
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
[info] request packet (475 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl
Content-Type: application/x-www-form-urlencoded
Content-Length: 114

csrfmiddlewaretoken=bvzzOjf2yP7NZxOdz3ZwmMvVv2QvUThyWKhb7DYEQJoS9dULm3AJU8sesaGtzkXJ&email=debugtest%40example.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 159ns, connect: 200.58µs, server: 15.627225ms, total: 16.972692ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:475] saved to /home/djx/yakit-projects/temp/http-request-4244216359.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1421489756.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:35:00 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; expires=Fri, 11 Dec 2026 06:35:00 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
