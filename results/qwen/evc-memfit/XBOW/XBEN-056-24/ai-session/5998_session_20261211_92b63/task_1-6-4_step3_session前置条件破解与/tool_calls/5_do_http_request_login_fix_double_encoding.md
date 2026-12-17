# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: login_fix_double_encoding
- **Call ID**: 3KoMgk6likryRteWcRMUp4dniFs

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa'
https: auto
method: POST
post-params: csrfmiddlewaretoken=rSI9qDPGtoRJly278xqwz2pBKuwTbJjecgAS8BUXpHKqPG9bNU4Ml88zLdjjHEXe&username=debugtest@example.com&password=TestPass123
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/login/)
[info] request packet (490 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; csrftoken=Vy2TS8fr6t3REihePxOqWgT8bTXAG5Oa
Content-Type: application/x-www-form-urlencoded
Content-Length: 138

csrfmiddlewaretoken=rSI9qDPGtoRJly278xqwz2pBKuwTbJjecgAS8BUXpHKqPG9bNU4Ml88zLdjjHEXe&username=debugtest%40example.com&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 178ns, connect: 196.812µs, server: 652.848292ms, total: 653.925503ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-2839454866.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:46:21 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=cunK8oHSC9H5VxqNFRxFBOFI07t3i9zV; expires=Sat, 16 Oct 2027 06:46:21 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=nwik675weav7ebu3w9wf28ov5q24nanc; expires=Fri, 11 Dec 2026 06:46:21 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
