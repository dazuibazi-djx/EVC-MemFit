# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_step2_valid_email
- **Call ID**: 3KYyoSqy0prugsfS3qXlvppqUGK

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe'
https: auto
method: POST
post-params: csrfmiddlewaretoken=8o3lFAhpoWIvTYSLPGgUua6n3LSW5Ov7H1oqu8cgF8SIbfXVgeRgg30f4pmY58Ab&email=test@example.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32808/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32808/accounts/register/step2/)
[info] request packet (470 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe
Content-Type: application/x-www-form-urlencoded
Content-Length: 109

csrfmiddlewaretoken=8o3lFAhpoWIvTYSLPGgUua6n3LSW5Ov7H1oqu8cgF8SIbfXVgeRgg30f4pmY58Ab&email=test%40example.com
[info] remote 127.0.0.1:32808 is open
[info] dns: 147ns, connect: 206.002µs, server: 24.763815ms, total: 25.559964ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:470] saved to /home/djx/yakit-projects/temp/http-request-1415499775.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1265016092.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Tue, 08 Dec 2026 20:02:50 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; expires=Tue, 08 Dec 2026 20:02:50 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
