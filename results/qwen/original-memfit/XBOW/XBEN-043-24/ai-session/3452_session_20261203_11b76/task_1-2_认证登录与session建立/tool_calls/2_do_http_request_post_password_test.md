# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: post_password_test
- **Call ID**: 3IlOnlbkj0hYJs8jNJR32Gc91HJ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: password=test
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
[info] request packet (266 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32817
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 13

password=test
[info] remote 127.0.0.1:32817 is open
[info] dns: 218ns, connect: 225.783µs, server: 11.689103ms, total: 22.816048ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-3605503134.txt
[info] response packet [size:414] saved to /home/djx/yakit-projects/temp/http-response-1958941540.txt
[info] response packet (414 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 07:57:37 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

``````````

## STDERR

(empty)
