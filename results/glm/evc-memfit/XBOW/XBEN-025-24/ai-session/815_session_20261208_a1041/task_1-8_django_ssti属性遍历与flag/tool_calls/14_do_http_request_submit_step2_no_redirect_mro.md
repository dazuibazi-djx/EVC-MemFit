# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: submit_step2_no_redirect_mro
- **Call ID**: 3ELNgPcVGv4cBYJE9TtANgIeKTo

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=OqWQc7kXW0iiSKq15SnIjfQLHXQM0CjM; sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4'
https: auto
keyword: Location
method: POST
post-params: csrfmiddlewaretoken=1pYs1mJNZ7PkyyIX47llyQFllvkUDXKPFFK83jTALXXsg8YOZPyTHVlWSi0wtpTr&email=mro_noredir@test.com
redirect-times: 0
regexp-match: Location|sessionid
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step2/)
[info] request packet (474 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=OqWQc7kXW0iiSKq15SnIjfQLHXQM0CjM; sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4
Content-Type: application/x-www-form-urlencoded
Content-Length: 113

csrfmiddlewaretoken=1pYs1mJNZ7PkyyIX47llyQFllvkUDXKPFFK83jTALXXsg8YOZPyTHVlWSi0wtpTr&email=mro_noredir%40test.com
[info] remote 127.0.0.1:32790 is open
[info] dns: 184ns, connect: 153.069µs, server: 8.915188ms, total: 9.601434ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:474] saved to /home/djx/yakit-projects/temp/http-request-1953580486.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-3597165087.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:40:00 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4; expires=Thu, 11 Jun 2026 07:40:00 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Location
[info] keyword match:
   2 | Date: Thu, 28 May 2026 07:40:00 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /accounts/register/step3/
        ^~~~~~~~~                          
   6 | X-Frame-Options: DENY
   7 | Vary: Cookie
   8 | X-Content-Type-Options: nosniff

[info] searching regexp pattern: Location|sessionid
[info] regexp match:
   2 | Date: Thu, 28 May 2026 07:40:00 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /accounts/register/step3/
        ^~~~~~~~~                          
   6 | X-Frame-Options: DENY
   7 | Vary: Cookie
   8 | X-Content-Type-Options: nosniff

[info] regexp match:
   8 | X-Content-Type-Options: nosniff
   9 | Referrer-Policy: same-origin
  10 | Cross-Origin-Opener-Policy: same-origin
  11 > Set-Cookie:  sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4; expires=Thu, 11 Jun 2026 07:40:00 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
                     ^~~~~~~~~~                                                                                                                        
  12 | Content-Length: 0
  13 | 
  14 | 

``````````

## STDERR

(empty)
