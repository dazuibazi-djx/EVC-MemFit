# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_lowercase_john
- **Call ID**: 3KcnOHJxnuOq3AXpqr1UuMGWwK5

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
url: http://127.0.0.1:32816/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32816/login)
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32816
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

username=john&password=password123
[info] remote 127.0.0.1:32816 is open
[info] dns: 251ns, connect: 187.353µs, server: 6.123272ms, total: 17.607961ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:279] saved to /home/djx/yakit-projects/temp/http-request-2578654098.txt
[info] response packet [size:521] saved to /home/djx/yakit-projects/temp/http-response-1034301776.txt
[info] response packet (521 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 04:28:09 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.as2zWQ.BpUTHRZRCGty8vne7kIeY-QQP1g; HttpOnly; Path=/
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
