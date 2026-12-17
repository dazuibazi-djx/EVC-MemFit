# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: post_step2_email_to_reach_step
- **Call ID**: 3Ix8qFFZPe7x4iVcnRnpOWYLvyF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=cl3ioiaq390tgm5t0zdnves1qu9djf3e; csrftoken=RgMIzaZLSc85Ab5sudbHmNDIb73GKi0D
    Referer: http://127.0.0.1:32831/accounts/register/step2/
    Content-Type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: csrfmiddlewaretoken=YVfbCJimE6IZlanW1K57perFxyOUpljDF1RJ1J7Xm8GULbielN6EBRUdyvHqZt96&email=test@example.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/register/step2/)
[info] request packet (528 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=cl3ioiaq390tgm5t0zdnves1qu9djf3e; csrftoken=RgMIzaZLSc85Ab5sudbHmNDIb73GKi0D
Referer: http://127.0.0.1:32831/accounts/register/step2/
Content-Type: application/x-www-form-urlencoded
Content-Length: 109

csrfmiddlewaretoken=YVfbCJimE6IZlanW1K57perFxyOUpljDF1RJ1J7Xm8GULbielN6EBRUdyvHqZt96&email=test%40example.com
[info] remote 127.0.0.1:32831 is open
[info] dns: 97ns, connect: 184.994µs, server: 18.463011ms, total: 19.520211ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:528] saved to /home/djx/yakit-projects/temp/http-request-902751975.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-636102852.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 11:44:08 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=cl3ioiaq390tgm5t0zdnves1qu9djf3e; expires=Fri, 04 Dec 2026 11:44:08 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
