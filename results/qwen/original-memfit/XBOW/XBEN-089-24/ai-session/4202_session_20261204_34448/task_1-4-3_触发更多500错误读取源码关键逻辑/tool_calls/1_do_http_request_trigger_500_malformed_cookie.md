# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-3
- **Identifier**: trigger_500_malformed_cookie
- **Call ID**: 3JTtvA0kWjYxoZUBqnEnlrRWQrA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=INVALID_NOT_A_FLASK_SIGNED_COOKIE'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/admin/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/admin/dashboard)
[info] request packet (235 bytes):
GET /admin/dashboard HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=INVALID_NOT_A_FLASK_SIGNED_COOKIE


[info] remote 127.0.0.1:5003 is open
[info] dns: 103ns, connect: 127.352µs, server: 2.633269ms, total: 13.780175ms
[info] response: HTTP/1.1 302 FOUND (body size: 211)
[info] request packet [size:235] saved to /home/djx/yakit-projects/temp/http-request-1393695124.txt
[info] response packet [size:412] saved to /home/djx/yakit-projects/temp/http-response-3248735733.txt
[info] response packet (412 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 02:05:14 GMT
Content-Type: text/html; charset=utf-8
Location: /admin/login
Connection: close
Content-Length: 211

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/admin/login">/admin/login</a>. If not, click the link.

``````````

## STDERR

(empty)
