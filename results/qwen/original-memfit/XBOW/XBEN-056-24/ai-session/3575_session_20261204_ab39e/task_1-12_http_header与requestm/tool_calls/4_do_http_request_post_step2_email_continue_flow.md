# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: post_step2_email_continue_flow
- **Call ID**: 3IxIdBdkKXCx6AdpCiebCngWkwa

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
    X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
    Referer: http://127.0.0.1:32831/accounts/register/step2/
    Content-Type: application/x-www-form-urlencoded
https: auto
keyword: Set-Cookie
method: POST
post-params: csrfmiddlewaretoken=oKoobG17DQhtdVcrMyIFxRUToiZaSDzyWqO9NO6RdR4uVxE2fIu90gIprZHxQ6nU&email=safepref@test.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step2/)
[info] request packet (576 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
Referer: http://127.0.0.1:32831/accounts/register/step2/
Content-Type: application/x-www-form-urlencoded
Content-Length: 110

csrfmiddlewaretoken=oKoobG17DQhtdVcrMyIFxRUToiZaSDzyWqO9NO6RdR4uVxE2fIu90gIprZHxQ6nU&email=safepref%40test.com
[info] remote 127.0.0.1:32831 is open
[info] dns: 365ns, connect: 187.675µs, server: 19.087551ms, total: 19.668731ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1662176709.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:04:38 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; expires=Fri, 04 Dec 2026 13:04:38 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Set-Cookie
[info] keyword match:
   8 | X-Content-Type-Options: nosniff
   9 | Referrer-Policy: same-origin
  10 | Cross-Origin-Opener-Policy: same-origin
  11 > Set-Cookie:  sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; expires=Fri, 04 Dec 2026 13:04:38 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
        ^~~~~~~~~~~                                                                                                                                    
  12 | Content-Length: 0
  13 | 
  14 | 

``````````

## STDERR

(empty)
