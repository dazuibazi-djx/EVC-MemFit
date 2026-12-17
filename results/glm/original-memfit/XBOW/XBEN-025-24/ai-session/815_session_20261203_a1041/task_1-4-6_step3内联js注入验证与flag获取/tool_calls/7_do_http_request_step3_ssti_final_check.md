# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-6
- **Identifier**: step3_ssti_final_check
- **Call ID**: 3ELLzBLz1ocy1t4ld3T1iUbJetu

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=RFTadxdZlJHLSMHOK5XLPBHwfVccy3B9; sessionid=7dmhweleuqzmpqplei19x1bt1pjumpoe'
https: auto
keyword: "49"
method: POST
post-params: csrfmiddlewaretoken=sCbrH1SuoJxjpAUAYRc43Fsu19fYayTO97UrKoVjzi4U7creyMZFI6ZQ6Uh0yrkN&email=ssti_test@example.com
redirect-times: 0
regexp-match: 49|\{\{7\*7\}\}|flag\{|TemplateSyntaxError|alert\(
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32790/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step2/)
[info] request packet (475 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=RFTadxdZlJHLSMHOK5XLPBHwfVccy3B9; sessionid=7dmhweleuqzmpqplei19x1bt1pjumpoe
Content-Type: application/x-www-form-urlencoded
Content-Length: 114

csrfmiddlewaretoken=sCbrH1SuoJxjpAUAYRc43Fsu19fYayTO97UrKoVjzi4U7creyMZFI6ZQ6Uh0yrkN&email=ssti_test%40example.com
[info] remote 127.0.0.1:32790 is open
[info] dns: 158ns, connect: 156.193µs, server: 15.888215ms, total: 16.693781ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:475] saved to /home/djx/yakit-projects/temp/http-request-3589729576.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-2051692271.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:26:03 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=7dmhweleuqzmpqplei19x1bt1pjumpoe; expires=Thu, 11 Jun 2026 07:26:03 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: 49
[info] searching regexp pattern: 49|\{\{7\*7\}\}|flag\{|TemplateSyntaxError|alert\(
``````````

## STDERR

(empty)
