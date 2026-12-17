# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-11
- **Identifier**: logout_post_csrf_method_tamper
- **Call ID**: 3EKtUFJFE5gG7oj10iR9cqzHpxq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4'
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32783/logout
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32783/logout)
[info] request packet (272 bytes):
POST /logout HTTP/1.1
Host: 127.0.0.1:32783
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahez1Q.UhmUbH2PZQpfv5slN3DRIsK-RV4


[info] remote 127.0.0.1:32783 is open
[info] dns: 479ns, connect: 138.944µs, server: 4.33002ms, total: 15.443661ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-623353968.txt
[info] response packet [size:547] saved to /home/djx/yakit-projects/temp/http-response-1685336655.txt
[info] response packet (547 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:31:42 GMT
Content-Type: text/html; charset=utf-8
Location: /
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=; Expires=Thu, 01 Jan 1970 00:00:00 GMT; Max-Age=0; HttpOnly; Path=/
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.

``````````

## STDERR

(empty)
