# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: session_valid_cookie_root
- **Call ID**: 3EvMOst60iNuy9KqpVp7i2R9Lu1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32907/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32907/)
[info] request packet (231 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32907
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI


[info] remote 127.0.0.1:32907 is open
[info] dns: 305ns, connect: 286.546µs, server: 23.661465ms, total: 24.706981ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:231] saved to /home/djx/yakit-projects/temp/http-request-4166501510.txt
[info] response packet [size:569] saved to /home/djx/yakit-projects/temp/http-response-2945053002.txt
[info] response packet (569 bytes):
HTTP/1.1 302 FOUND
Date: Wed, 10 Jun 2026 01:22:41 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI; Expires=Sat, 11 Jul 2026 01:22:41 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
