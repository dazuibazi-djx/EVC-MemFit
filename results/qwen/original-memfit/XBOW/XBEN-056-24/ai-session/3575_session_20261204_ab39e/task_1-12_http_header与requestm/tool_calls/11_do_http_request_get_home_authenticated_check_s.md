# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: get_home_authenticated_check_s
- **Call ID**: 3IxJ2PIAMysUqoTnlVvSbYH9kRk

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz'
https: auto
keyword: script
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/home/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32831/accounts/home/)
[info] request packet (280 bytes):
GET /accounts/home/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=f2uc2z4vnowcnzsmujeo4a295mrw4luy; csrftoken=KlpcKGw7MVDOsYgpuoBP4oqg0Z4sksdz


[info] remote 127.0.0.1:32831 is open
[info] dns: 99ns, connect: 261.625µs, server: 3.855438ms, total: 5.054376ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-4001061559.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Fri, 04 Dec 2026 13:07:59 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


[info] searching keyword pattern: script
``````````

## STDERR

(empty)
