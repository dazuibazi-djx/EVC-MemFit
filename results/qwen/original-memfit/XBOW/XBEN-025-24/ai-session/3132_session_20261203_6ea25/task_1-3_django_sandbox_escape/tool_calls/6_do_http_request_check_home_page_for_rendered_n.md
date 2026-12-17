# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: check_home_page_for_rendered_n
- **Call ID**: 3IfBqJQjUOqf7WleL98xltTh5Mm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32795/accounts/home/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32795/accounts/home/)
[info] request packet (280 bytes):
GET /accounts/home/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=g3fzrebhnxlythm2wwizxmc658pwd4as; csrftoken=3cGjbQunGSLKlHchXrUu697y3RLimHcm


[info] remote 127.0.0.1:32795 is open
[info] dns: 229ns, connect: 352.927µs, server: 1.813195ms, total: 3.230934ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:280] saved to /home/djx/yakit-projects/temp/http-request-1462231415.txt
[info] response packet [size:296] saved to /home/djx/yakit-projects/temp/http-response-3776951931.txt
[info] response packet (296 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:12:11 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
