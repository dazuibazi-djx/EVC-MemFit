# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: concurrent_login_baseline_10
- **Call ID**: 3EvcCVj1Q08dSdqtDYi0PwoIDlx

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
url: http://127.0.0.1:32908/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32908/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32908
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32908 is open
[info] dns: 85ns, connect: 217.772µs, server: 136.97877ms, total: 138.278481ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-2862839352.txt
[info] response packet [size:581] saved to /home/djx/yakit-projects/temp/http-response-3599929197.txt
[info] response packet (581 bytes):
HTTP/1.1 302 FOUND
Date: Wed, 10 Jun 2026 03:32:37 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=8xvRl_w2M0OVqXiMrj0tuPGhG98ayhIo2_QMgmXRVzk; Expires=Sat, 11 Jul 2026 03:32:37 GMT; HttpOnly; Path=/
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
