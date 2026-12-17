# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Call ID**: 3ELNmK2JiolQwhL8aJIm5SpA9yI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: __mro__
method: GET
packet: |
    GET /accounts/register/step3/ HTTP/1.1
    Host: 127.0.0.1:32790
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Cookie: sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4
    Accept: text/html,application/xhtml+xml
    Connection: close
redirect-times: 0
regexp-match: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert|class|tuple|<class
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32790/accounts/register/step3/ (https=false)
[info] request packet (306 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=5c7qh6mu1iqgfvwwpkwxmk40f99cerm4
Accept: text/html,application/xhtml+xml
Connection: close


[info] remote 127.0.0.1:32790 is open
[info] dns: 361ns, connect: 225.437µs, server: 6.435435ms, total: 7.148096ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:306] saved to /home/djx/yakit-projects/temp/http-request-2390166813.txt
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-1902842630.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Thu, 28 May 2026 07:40:47 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching keyword pattern: __mro__
[info] searching regexp pattern: __mro__|WSGIRequest|HttpRequest|object|flag\{|builtins|subclasses|alert|class|tuple|<class
``````````

## STDERR

(empty)
