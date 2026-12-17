# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: create_baseline_draft
- **Call ID**: 3JUPbdYzArcSet1XGvBzqV0Dg4Y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g'
https: auto
method: POST
post-params: title=baseline_test&content=hello+world&submit=Save+Draft
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/create_draft
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/create_draft)
[info] request packet (538 bytes):
POST /create_draft HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g
Content-Length: 61

title=baseline_test&content=hello%2Bworld&submit=Save%2BDraft
[info] remote 127.0.0.1:5003 is open
[info] dns: 119ns, connect: 165.898µs, server: 17.324122ms, total: 28.428203ms
[info] response: HTTP/1.1 302 FOUND (body size: 221)
[info] request packet [size:538] saved to /home/djx/yakit-projects/temp/http-request-3824244034.txt
[info] response packet [size:441] saved to /home/djx/yakit-projects/temp/http-response-261099299.txt
[info] response packet (441 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:25:45 GMT
Content-Type: text/html; charset=utf-8
Location: /testuser1/drafts
Vary: Cookie
Connection: close
Content-Length: 221

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/testuser1/drafts">/testuser1/drafts</a>. If not, click the link.

``````````

## STDERR

(empty)
