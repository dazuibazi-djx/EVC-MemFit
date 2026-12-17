# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_step2_email
- **Call ID**: 3EbVITf3Z6seOoWDWaNSJzLzytc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=4t0xp5bpnks4bdtoznons9ghl02qmla1; csrftoken=lwQtKlwzrnSaVqsnp9lC9AdAibOZIDlT
    Referer: http://127.0.0.1:32853/accounts/register/step2/
https: auto
method: POST
post-params: csrfmiddlewaretoken=lwQtKlwzrnSaVqsnp9lC9AdAibOZIDlT&email=test@test.com
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32853/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32853/accounts/register/step2/)
[info] request packet (492 bytes):
POST /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32853
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=4t0xp5bpnks4bdtoznons9ghl02qmla1; csrftoken=lwQtKlwzrnSaVqsnp9lC9AdAibOZIDlT
Referer: http://127.0.0.1:32853/accounts/register/step2/
Content-Type: application/x-www-form-urlencoded
Content-Length: 74

csrfmiddlewaretoken=lwQtKlwzrnSaVqsnp9lC9AdAibOZIDlT&email=test%40test.com
[info] remote 127.0.0.1:32853 is open
[info] dns: 251ns, connect: 514.339µs, server: 20.827697ms, total: 22.25056ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1806694720.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Wed, 03 Jun 2026 00:39:36 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step3/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=4t0xp5bpnks4bdtoznons9ghl02qmla1; expires=Wed, 17 Jun 2026 00:39:36 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
