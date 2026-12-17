# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: login_lowercase_john
- **Call ID**: 3ETeOYCoN2dNgKCvpn6RTx7y5j0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=john&password=password123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32837/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32837/login)
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32837
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

username=john&password=password123
[info] remote 127.0.0.1:32837 is open
[info] dns: 163ns, connect: 185.999µs, server: 2.670986ms, total: 13.550995ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:279] saved to /home/djx/yakit-projects/temp/http-request-3413763977.txt
[info] response packet [size:521] saved to /home/djx/yakit-projects/temp/http-response-3755053244.txt
[info] response packet (521 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sun, 31 May 2026 05:55:54 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.ahvNag.cFHGso9Itn-_bNCRXFEiSqmzNi0; HttpOnly; Path=/
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.

``````````

## STDERR

(empty)
