# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7-1
- **Identifier**: login_ssti7x7_check_prefs
- **Call ID**: 3KoSQy4pjxNriP8LszUFBh4YepE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=blVmCpGVfUOGKHKYppFtAcfHCZs7kjth'
https: auto
method: POST
post-params: csrfmiddlewaretoken=LIkM8swSyMM99857DZwVhwkDulYje85UMT5YAH2DDwqFJFFVSe1eHypaWaggoho1&username=ssti7x7@example.com&password=Str0ngPass!23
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
[info] request packet (448 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=blVmCpGVfUOGKHKYppFtAcfHCZs7kjth
Content-Type: application/x-www-form-urlencoded
Content-Length: 140

csrfmiddlewaretoken=LIkM8swSyMM99857DZwVhwkDulYje85UMT5YAH2DDwqFJFFVSe1eHypaWaggoho1&username=ssti7x7%40example.com&password=Str0ngPass%2123
[info] remote 127.0.0.1:32842 is open
[info] dns: 165ns, connect: 190.722µs, server: 656.011221ms, total: 657.455557ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-3951262556.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 07:33:37 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=Ld0Yt20UB7cLSPRhrJlYarmHLLyoATKh; expires=Sat, 16 Oct 2027 07:33:37 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=zrhmt05rgzbybvf0t4bazw1adf0106fh; expires=Fri, 11 Dec 2026 07:33:37 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
