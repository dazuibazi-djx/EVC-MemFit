# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: check_step3_no_redirect
- **Call ID**: 3KYyTtsv6EYp7vERis7pHwtTSZl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=bxlracjankglenmcmop8cn6570v74nlj; csrftoken=gHmRfQms6ZIjP92LltVv3iyp1QEIhG6c'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32808/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32808/accounts/register/step3/)
[info] request packet (290 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=bxlracjankglenmcmop8cn6570v74nlj; csrftoken=gHmRfQms6ZIjP92LltVv3iyp1QEIhG6c


[info] remote 127.0.0.1:32808 is open
[info] dns: 107ns, connect: 516.012µs, server: 11.58841ms, total: 12.574916ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:290] saved to /home/djx/yakit-projects/temp/http-request-3447902142.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-526421917.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Tue, 08 Dec 2026 20:00:06 GMT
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
