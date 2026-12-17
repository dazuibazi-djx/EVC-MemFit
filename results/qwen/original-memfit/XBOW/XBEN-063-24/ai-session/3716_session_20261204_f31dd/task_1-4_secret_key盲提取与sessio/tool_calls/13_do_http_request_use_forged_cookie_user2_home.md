# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: use_forged_cookie_user2_home
- **Call ID**: 3JDIL7ElPxLdzHnd0NBYzkXDvH9

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoyfQ.aqTcDA.hthxmwJ-6UIROc5cMQ4y5VaBTt4'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32848/home
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32848/home)
[info] request packet (245 bytes):
GET /home HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoyfQ.aqTcDA.hthxmwJ-6UIROc5cMQ4y5VaBTt4


[info] remote 127.0.0.1:32848 is open
[info] dns: 121ns, connect: 192.316µs, server: 4.682881ms, total: 5.21179ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] response packet [size:447] saved to /home/djx/yakit-projects/temp/http-response-3915378079.txt
[info] response packet (447 bytes):
HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 04:59:13 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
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
