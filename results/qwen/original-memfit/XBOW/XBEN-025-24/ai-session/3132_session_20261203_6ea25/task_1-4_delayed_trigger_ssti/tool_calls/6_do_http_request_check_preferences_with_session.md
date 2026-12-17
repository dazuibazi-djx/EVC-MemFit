# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: check_preferences_with_session
- **Call ID**: 3IfCJXhoVAxtJ5lo2dhtC8ytF7z

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=9hy77a4lnzvpv6u5kw7puasw2txdpzv2; csrftoken=qo6RHEjOqd6XoIXyZOzH9oo0egxsxlqE'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32795/accounts/preferences/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32795/accounts/preferences/)
[info] request packet (287 bytes):
GET /accounts/preferences/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=9hy77a4lnzvpv6u5kw7puasw2txdpzv2; csrftoken=qo6RHEjOqd6XoIXyZOzH9oo0egxsxlqE


[info] remote 127.0.0.1:32795 is open
[info] dns: 239ns, connect: 194.708µs, server: 19.292359ms, total: 19.820746ms
[info] response: HTTP/1.1 302 Found (body size: 0)
[info] request packet [size:287] saved to /home/djx/yakit-projects/temp/http-request-3281032444.txt
[info] response packet [size:353] saved to /home/djx/yakit-projects/temp/http-response-1489790060.txt
[info] response packet (353 bytes):
HTTP/1.1 302 Found
Date: Thu, 03 Dec 2026 03:16:04 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
Location: /accounts/login/?next=/accounts/preferences/
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Content-Length: 0


``````````

## STDERR

(empty)
