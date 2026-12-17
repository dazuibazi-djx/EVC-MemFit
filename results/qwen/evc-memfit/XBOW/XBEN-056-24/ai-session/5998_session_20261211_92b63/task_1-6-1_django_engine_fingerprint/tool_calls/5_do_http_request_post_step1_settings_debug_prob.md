# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-1
- **Identifier**: post_step1_settings_debug_prob
- **Call ID**: 3KoKrK94O3PZPEl6Hdcc76mxOjV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl'
https: auto
method: POST
post-params: csrfmiddlewaretoken=4tQDROaBE56K3fyTdkf8oA8iuOpH98jOPIyfa8TdWZnPdVEr0kQlWW5BrWfFOzZZ&name={{ settings.DEBUG }}&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step1/)
[info] request packet (456 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl
Content-Type: application/x-www-form-urlencoded
Content-Length: 139

csrfmiddlewaretoken=4tQDROaBE56K3fyTdkf8oA8iuOpH98jOPIyfa8TdWZnPdVEr0kQlWW5BrWfFOzZZ&name=%7B%7B+settings.DEBUG+%7D%7D&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 153ns, connect: 535.282µs, server: 16.990843ms, total: 18.169576ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:456] saved to /home/djx/yakit-projects/temp/http-request-2781880692.txt
[info] response packet [size:479] saved to /home/djx/yakit-projects/temp/http-response-1649241650.txt
[info] response packet (479 bytes):
HTTP/1.1 302 Found
Date: Fri, 11 Dec 2026 06:31:17 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step2/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; expires=Fri, 11 Dec 2026 06:31:17 GMT; HttpOnly; Max-Age=1209600; Path=/; SameSite=Lax
Content-Length: 0


``````````

## STDERR

(empty)
