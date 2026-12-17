# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7-2
- **Identifier**: post_step2_email_advance_step3
- **Call ID**: 3KoTFAtVVW0wTBMcztMrI73mWJo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=nikkfoaflptg827dzy3pto6ueg12hnrt; csrftoken=cDdIk1GjidZxGKyrJ6E7WTyjuh1tEB8w'
https: auto
method: POST
post-params: csrfmiddlewaretoken=MtO7eHXmBZEAhZC5pXENxQKqXxU1il3DOWRFoytvJ2tXNz0mYT8Kjz8zhELkMM1Z&email=ssti_trigger@test.com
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
[info] request packet (475 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=nikkfoaflptg827dzy3pto6ueg12hnrt; csrftoken=cDdIk1GjidZxGKyrJ6E7WTyjuh1tEB8w
Content-Type: application/x-www-form-urlencoded
Content-Length: 114

csrfmiddlewaretoken=MtO7eHXmBZEAhZC5pXENxQKqXxU1il3DOWRFoytvJ2tXNz0mYT8Kjz8zhELkMM1Z&email=ssti_trigger%40test.com
[info] remote 127.0.0.1:32842 is open
[info] dns: 165ns, connect: 203.778µs, server: 14.626311ms, total: 15.443761ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1512704087.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:40:15 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=nikkfoaflptg827dzy3pto6ueg12hnrt; expires=Fri, 11 Dec 2026 07:40:15 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
