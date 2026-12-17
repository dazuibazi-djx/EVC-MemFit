# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3_intent
- **Identifier**: user_id_idor_fuzz_test
- **Call ID**: 3ETxkeF9ysVgpgp9s3CVGttFulf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=test&password=test&user_id=10031
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32844/password/test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32844/password/test)
[info] request packet (294 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32844
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

username=test&password=test&user_id=10031
[info] remote 127.0.0.1:32844 is open
[info] dns: 158ns, connect: 188.5µs, server: 17.827749ms, total: 28.855044ms
[info] response: HTTP/1.1 302 FOUND (body size: 235)
[info] request packet [size:294] saved to /home/djx/yakit-projects/temp/http-request-3593138348.txt
[info] response packet [size:624] saved to /home/djx/yakit-projects/temp/http-response-3040983179.txt
[info] response packet (624 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:35:05 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard?username=test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvyuQ.UjHORTZhncqsMJZOAYB0bpH0EKk; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard?username=test">/dashboard?username=test</a>. If not, click the link.

``````````

## STDERR

(empty)
