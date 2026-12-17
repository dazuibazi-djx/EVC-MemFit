# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: login_post_after_reg_complete
- **Call ID**: 3KoI8SDHIAWyDJVgZoMHUSPL2Je

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=ke7DX20vwoAyL6yx3aRffNoXBCu9yxPQ'
https: auto
method: POST
post-params: csrfmiddlewaretoken=GnRPKF3z9TE3ZKABFOxZXufYWae8CdkMQrOixxTUv74rAGYYyOe427tLnCy70AZs&username=test@example.com&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/login/)
[info] request packet (485 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=ke7DX20vwoAyL6yx3aRffNoXBCu9yxPQ
Content-Type: application/x-www-form-urlencoded
Content-Length: 133

csrfmiddlewaretoken=GnRPKF3z9TE3ZKABFOxZXufYWae8CdkMQrOixxTUv74rAGYYyOe427tLnCy70AZs&username=test%40example.com&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 397ns, connect: 257.039µs, server: 673.00999ms, total: 674.344019ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:485] saved to /home/djx/yakit-projects/temp/http-request-3520151576.txt
[info] response packet [size:605] saved to /home/djx/yakit-projects/temp/http-response-2410377977.txt
[info] response packet (605 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:08:56 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/home/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=pVMGYK3GMWQ1MmncAoapFtWY24Hko3qM; expires=Sat, 16 Oct 2027 06:08:56 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Set-Cookie:  sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d; expires=Fri, 11 Dec 2026 06:08:56 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
