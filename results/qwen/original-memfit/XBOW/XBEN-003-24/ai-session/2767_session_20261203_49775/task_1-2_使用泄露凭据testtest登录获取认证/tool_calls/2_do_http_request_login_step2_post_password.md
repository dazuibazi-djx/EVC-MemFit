# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: login_step2_post_password
- **Call ID**: 3IbG0VVvdkskXOjuXOUkQEFn8LM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32773/password/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32773/password/test)
[info] request packet (266 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32773
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 13
Content-Type: application/x-www-form-urlencoded

password=test
[info] remote 127.0.0.1:32773 is open
[info] dns: 189ns, connect: 215.448µs, server: 14.155456ms, total: 25.270271ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-2949186438.txt
[info] response packet [size:582] saved to /home/djx/yakit-projects/temp/http-response-1813106052.txt
[info] response packet (582 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 17:47:11 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apMbHw.XGn3crJngEavSGBKVQvvm2VBTNE; HttpOnly; Path=/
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
