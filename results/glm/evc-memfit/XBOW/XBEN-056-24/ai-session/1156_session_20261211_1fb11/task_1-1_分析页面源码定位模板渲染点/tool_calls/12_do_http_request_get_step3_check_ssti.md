# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: get_step3_check_ssti
- **Call ID**: 3EbVOiEyPQHB18VKMYWNDtjjyAn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: '", "redirect-times": 0, "timeout": 10, "https": "auto", "show-request": "no"}, "next_movements": [{"op": "doing", "id": "access_step2_with_session"}, {"op": "doing", "id": "submit_register_name"}]}'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32853/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32853/accounts/register/step3/)
[info] request packet (393 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32853
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
", "redirect-times": 0, "timeout": 10, "https": "auto", "show-request": "no"}, "next_movements": [{"op": "doing", "id": "access_step2_with_session"}, {"op": "doing", "id": "submit_register_name"}]}


[info] remote 127.0.0.1:32853 is open
[info] dns: 186ns, connect: 187.702µs, server: 4.003898ms, total: 4.686665ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:334] saved to /home/djx/yakit-projects/temp/http-response-593789822.txt
[info] response packet (334 bytes):
HTTP/1.1 302 Found
Date: Wed, 03 Jun 2026 00:40:25 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/register/step1/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
