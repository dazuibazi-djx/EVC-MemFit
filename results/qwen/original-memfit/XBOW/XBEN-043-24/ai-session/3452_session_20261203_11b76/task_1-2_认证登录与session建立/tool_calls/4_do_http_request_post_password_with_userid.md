# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: post_password_with_userid
- **Call ID**: 3IlOrGcyoPcSowzu0KWAgmdJPcS

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&user_id=10032&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32817/password/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32817/password/test)
[info] request packet (294 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32817
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

username=test&user_id=10032&password=test
[info] remote 127.0.0.1:32817 is open
[info] dns: 285ns, connect: 155.762µs, server: 17.609929ms, total: 28.444185ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:294] saved to /home/djx/yakit-projects/temp/http-request-81959516.txt
[info] response packet [size:585] saved to /home/djx/yakit-projects/temp/http-response-1124757087.txt
[info] response packet (585 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 07:58:05 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoiMTAwMzIifQ.apfXDQ.di1_ybpTekttHahuNfmx8X3X8lY; HttpOnly; Path=/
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
