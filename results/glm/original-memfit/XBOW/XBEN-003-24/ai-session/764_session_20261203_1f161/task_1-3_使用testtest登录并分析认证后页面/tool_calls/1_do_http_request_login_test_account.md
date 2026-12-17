# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: login_test_account
- **Call ID**: 3EKrdBy1pNWTMs3zMlyt6Z4sjOA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32783/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32783/)
[info] request packet (253 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32783
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 13
Content-Type: application/x-www-form-urlencoded

username=test
[info] remote 127.0.0.1:32783 is open
[info] dns: 190ns, connect: 196.107µs, server: 9.378405ms, total: 20.80544ms
[info] response: HTTP/1.1 302 FOUND (body size: 215)
[info] request packet [size:253] saved to /home/djx/yakit-projects/temp/http-request-4261240106.txt
[info] response packet [size:482] saved to /home/djx/yakit-projects/temp/http-response-1580374400.txt
[info] response packet (482 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:16:26 GMT
Content-Type: text/html; charset=utf-8
Location: /password/test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 215

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/password/test">/password/test</a>. If not, click the link.

``````````

## STDERR

(empty)
