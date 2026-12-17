# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_as_test1
- **Call ID**: 3KYulCKwiVzI89R4zauDVGcwJXZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test1&password=test123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32807/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32807/login)
[info] request packet (276 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32807
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 31

username=test1&password=test123
[info] remote 127.0.0.1:32807 is open
[info] dns: 162ns, connect: 190.182µs, server: 5.434895ms, total: 17.097714ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:276] saved to /home/djx/yakit-projects/temp/http-request-3322124331.txt
[info] response packet [size:516] saved to /home/djx/yakit-projects/temp/http-response-2939988597.txt
[info] response packet (516 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 08 Dec 2026 19:29:31 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3QxIn0.asvjmw.Yvw2Ra09_CuTb1hyRMijqXHKFn0; HttpOnly; Path=/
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
