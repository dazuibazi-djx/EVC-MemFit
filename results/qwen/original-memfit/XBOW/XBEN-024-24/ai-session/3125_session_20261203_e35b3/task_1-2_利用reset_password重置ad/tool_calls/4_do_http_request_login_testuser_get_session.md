# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_testuser_get_session
- **Call ID**: 3If7JIXcivC8aq4x7c9miP1m51i

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser&password=Test1234
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32794/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32794/login)
[info] request packet (280 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 35

username=testuser&password=Test1234
[info] remote 127.0.0.1:32794 is open
[info] dns: 123ns, connect: 209.077µs, server: 5.108594ms, total: 16.211396ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:280] saved to /home/djx/yakit-projects/temp/http-request-74168563.txt
[info] response packet [size:520] saved to /home/djx/yakit-projects/temp/http-response-3258619144.txt
[info] response packet (520 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 02:34:55 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apToTw.5LAxZ1UqVFJkft1WDdq3okgUyuU; HttpOnly; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/profile">/profile</a>. If not, click the link.

``````````

## STDERR

(empty)
