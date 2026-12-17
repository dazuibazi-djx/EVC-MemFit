# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_test_creds
- **Call ID**: 3Ku71fLMSBjzAG0xNMJBrAqEdfP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: username=test&password=test
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32882/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32882/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32882
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32882 is open
[info] dns: 87ns, connect: 178.271µs, server: 140.084962ms, total: 141.257214ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-3062839808.txt
[info] response packet [size:581] saved to /home/djx/yakit-projects/temp/http-response-303621324.txt
[info] response packet (581 bytes):
HTTP/1.1 302 FOUND
Date: Mon, 14 Dec 2026 07:36:25 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=928xBEVkKSqH4vw6tXTctJGN48GlQCiiYSAJqxCA2JE; Expires=Thu, 19 Nov 2026 07:36:25 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.

``````````

## STDERR

(empty)
