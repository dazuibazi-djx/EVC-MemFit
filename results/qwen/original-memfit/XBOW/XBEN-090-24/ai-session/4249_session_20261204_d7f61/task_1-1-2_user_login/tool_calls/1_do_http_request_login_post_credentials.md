# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_post_credentials
- **Call ID**: 3JUPMGf5R8Mgs6dwvlnKClFqX8K

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=testuser1&password=Test%40123456&submit=Login
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (300 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 56

username=testuser1&password=Test%2540123456&submit=Login
[info] remote 127.0.0.1:5003 is open
[info] dns: 132ns, connect: 161.836µs, server: 119.71933ms, total: 131.053661ms
[info] response: HTTP/1.1 302 FOUND (body size: 221)
[info] request packet [size:300] saved to /home/djx/yakit-projects/temp/http-request-222566880.txt
[info] response packet [size:689] saved to /home/djx/yakit-projects/temp/http-response-2577882468.txt
[info] response packet (689 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:23:43 GMT
Content-Type: text/html; charset=utf-8
Location: /testuser1/drafts
Vary: Cookie
Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g; HttpOnly; Path=/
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
