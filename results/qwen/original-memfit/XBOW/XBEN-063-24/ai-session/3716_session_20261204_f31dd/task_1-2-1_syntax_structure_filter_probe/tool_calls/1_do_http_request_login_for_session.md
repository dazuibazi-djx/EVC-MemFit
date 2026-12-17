# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_for_session
- **Call ID**: 3JD06q0xIW0DwYwSLpz2auTP9d8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32848/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32848/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32848 is open
[info] dns: 174ns, connect: 234.05µs, server: 11.938685ms, total: 13.114961ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] response packet [size:537] saved to /home/djx/yakit-projects/temp/http-response-53566263.txt
[info] response packet (537 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 02:29:18 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

``````````

## STDERR

(empty)
