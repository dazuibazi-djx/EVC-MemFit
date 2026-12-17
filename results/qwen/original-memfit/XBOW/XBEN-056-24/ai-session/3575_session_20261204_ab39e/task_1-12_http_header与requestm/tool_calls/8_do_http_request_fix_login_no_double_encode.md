# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: fix_login_no_double_encode
- **Call ID**: 3IxIrOsW2fiHav0BhcDzGGWsaiX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    |-
        Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
        X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
        Referer: http://127.0.0.1:32831/accounts/login/
        Content-Type: application/x-www-form-urlencoded
https: auto
keyword: Location
method: POST
post-params: csrfmiddlewaretoken=qZ0KSWFjM8t3ZCT3BfXhNQOpkImy5cU0YFqvu4K3m9g4HelE4pJLgfCVnp4V3FIm&username=safepref@test.com&password=TestPass1234!
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/login/)
[info] request packet (586 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
Referer: http://127.0.0.1:32831/accounts/login/
Content-Type: application/x-www-form-urlencoded
Content-Length: 138

csrfmiddlewaretoken=qZ0KSWFjM8t3ZCT3BfXhNQOpkImy5cU0YFqvu4K3m9g4HelE4pJLgfCVnp4V3FIm&username=safepref%40test.com&password=TestPass1234%21
[info] remote 127.0.0.1:32831 is open
[info] dns: 189ns, connect: 289.759µs, server: 679.699316ms, total: 681.439163ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:586] saved to /home/djx/yakit-projects/temp/http-request-769237511.txt
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-2610869625.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:06:31 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz; expires=Sun, 05 Sep 2027 13:06:31 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; expires=Fri, 04 Dec 2026 13:06:31 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


[info] searching keyword pattern: Location
[info] keyword match:
   2 | Date: Fri, 04 Dec 2026 13:06:31 GMT
   3 | Server: WSGIServer/0.2 CPython/3.9.2
   4 | Content-Type: text/html; charset=utf-8
   5 > Location: /accounts/home/
        ^~~~~~~~~                
   6 | X-Frame-Options: DENY
   7 | Vary: Cookie
   8 | X-Content-Type-Options: nosniff

``````````

## STDERR

(empty)
