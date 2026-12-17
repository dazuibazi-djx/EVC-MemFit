# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_step1_ssti_fresh_session
- **Call ID**: 3KYyeGtFWRHtdvylmPh5oGxLNUT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe'
https: auto
method: POST
post-params: csrfmiddlewaretoken=qvKKb1Cq9Lsqz6zWr1jrTZHJh6V2Wqp2Z85P0zxhqXCDRnE6SzUNFSBBiKp4WKu6&name={{7*7}}&password=testpassword123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32808/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32808/accounts/register/step1/)
[info] request packet (449 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe
Content-Type: application/x-www-form-urlencoded
Content-Length: 132

csrfmiddlewaretoken=qvKKb1Cq9Lsqz6zWr1jrTZHJh6V2Wqp2Z85P0zxhqXCDRnE6SzUNFSBBiKp4WKu6&name=%7B%7B7%2A7%7D%7D&password=testpassword123
[info] remote 127.0.0.1:32808 is open
[info] dns: 153ns, connect: 237.184µs, server: 22.761778ms, total: 23.791987ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:449] saved to /home/djx/yakit-projects/temp/http-request-962685753.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1281998510.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Tue, 08 Dec 2026 20:01:29 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; expires=Tue, 08 Dec 2026 20:01:29 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
