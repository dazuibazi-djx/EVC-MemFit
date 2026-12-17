# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: post_with_valid_cookies_wrong_
- **Call ID**: 3JXQCNzPtPnhW4LoVgnBgroHJiD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: captcha=e1FGZBoN84hig3Jur3CLI3oP1RtjVDau8ceUYBYVPyY=; session=eyJjc3JmX3Rva2VuIjoiOWY2MDkzYWRlMTJkMmFmZTFmY2MyZTE5ZWIzYWNhN2JhMmE4YTA5ZCJ9.aq5A7A.EbQ9jBZxTWdmS37QoBY1raNgXmg
    Content-Type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: csrf_token=IjlmNjA5M2FkZTEyZDJhZmUxZmNjMmUxOWViM2FjYTdiYTJhOGEwOWQi.aq5A7A.gvV5Ynv7qpKXPzhK_QW03n03W9I&username=testuser2&captcha=wrongvalue
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32782/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32782/)
[info] request packet (564 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32782
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: captcha=e1FGZBoN84hig3Jur3CLI3oP1RtjVDau8ceUYBYVPyY=; session=eyJjc3JmX3Rva2VuIjoiOWY2MDkzYWRlMTJkMmFmZTFmY2MyZTE5ZWIzYWNhN2JhMmE4YTA5ZCJ9.aq5A7A.EbQ9jBZxTWdmS37QoBY1raNgXmg
Content-Type: application/x-www-form-urlencoded
Content-Length: 140

csrf_token=IjlmNjA5M2FkZTEyZDJhZmUxZmNjMmUxOWViM2FjYTdiYTJhOGEwOWQi.aq5A7A.gvV5Ynv7qpKXPzhK_QW03n03W9I&username=testuser2&captcha=wrongvalue
[info] remote 127.0.0.1:32782 is open
[info] dns: 266ns, connect: 250.46µs, server: 6.410778ms, total: 7.210014ms
[info] response: HTTP/1.1 403 FORBIDDEN (body size: 16)
[info] request packet [size:564] saved to /home/djx/yakit-projects/temp/http-request-2407987087.txt
[info] response packet [size:210] saved to /home/djx/yakit-projects/temp/http-response-1499833543.txt
[info] response packet (210 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/2.2.3 Python/3.8.20
Date: Fri, 04 Dec 2026 08:00:04 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Connection: close
Content-Length: 16

Invalid CAPTCHA!
``````````

## STDERR

(empty)
