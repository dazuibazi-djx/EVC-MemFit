# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_john_lowercase
- **Call ID**: 3IgOfmRklqFjVZgiWTrESxgqN7N

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=john&password=password123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32802/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32802/login)
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32802
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

username=john&password=password123
[info] remote 127.0.0.1:32802 is open
[info] dns: 205ns, connect: 205.386µs, server: 6.041123ms, total: 17.438239ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:279] saved to /home/djx/yakit-projects/temp/http-request-3684807244.txt
[info] response packet [size:521] saved to /home/djx/yakit-projects/temp/http-response-37412687.txt
[info] response packet (521 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:27:30 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0; HttpOnly; Path=/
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
