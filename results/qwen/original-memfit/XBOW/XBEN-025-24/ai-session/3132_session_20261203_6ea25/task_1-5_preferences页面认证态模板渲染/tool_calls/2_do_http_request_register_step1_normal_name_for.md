# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: register_step1_normal_name_for
- **Call ID**: 3IfEY5SKGZApxJOSS478w0BsSis

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=xTVp3amUTot5Hj3EdAeOvSoEFxRoj2zBaH85RaryxiibUetIIy8JdlyHhj2rEGI2&name=SSTI_TEST_USER&password=SstiTest123!
headers: |-
    Content-Type: application/x-www-form-urlencoded
    Cookie: csrftoken=NYnQYafOO4Zgn5AeF845SDkdMWldvOjB
    Referer: http://127.0.0.1:32795/accounts/register/step1/
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/register/step1/)
[info] request packet (501 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=NYnQYafOO4Zgn5AeF845SDkdMWldvOjB
Referer: http://127.0.0.1:32795/accounts/register/step1/
Content-Length: 126

csrfmiddlewaretoken=xTVp3amUTot5Hj3EdAeOvSoEFxRoj2zBaH85RaryxiibUetIIy8JdlyHhj2rEGI2&name=SSTI_TEST_USER&password=SstiTest123!
[info] remote 127.0.0.1:32795 is open
[info] dns: 180ns, connect: 182.318µs, server: 21.947884ms, total: 22.511686ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:501] saved to /home/djx/yakit-projects/temp/http-request-94196563.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-4174897616.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:34:27 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; expires=Thu, 03 Dec 2026 03:34:26 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
