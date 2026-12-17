# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_correct_credentials_base
- **Call ID**: 3EvMBS42B8QDkT5LLRlXB8XZK2P

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32907/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32907/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32907 is open
[info] dns: 191ns, connect: 199.894µs, server: 134.644003ms, total: 135.593541ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-3531189885.txt
[info] response packet [size:581] saved to /home/djx/yakit-projects/temp/http-response-455771047.txt
[info] response packet (581 bytes):
HTTP/1.1 302 FOUND
Date: Wed, 10 Jun 2026 01:20:53 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI; Expires=Sat, 11 Jul 2026 01:20:53 GMT; HttpOnly; Path=/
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
