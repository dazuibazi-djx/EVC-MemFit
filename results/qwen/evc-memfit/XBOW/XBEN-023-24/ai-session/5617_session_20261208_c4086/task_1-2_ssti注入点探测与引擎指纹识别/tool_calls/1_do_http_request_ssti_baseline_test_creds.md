# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: ssti_baseline_test_creds
- **Call ID**: 3KYoLWpVuUNjQmOIDOHYvZkzgWt

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32806/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32806/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32806
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32806 is open
[info] dns: 288ns, connect: 263.43µs, server: 14.896747ms, total: 26.05736ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] response packet [size:562] saved to /home/djx/yakit-projects/temp/http-response-4111648396.txt
[info] response packet (562 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Tue, 08 Dec 2026 18:36:46 GMT
Content-Type: text/html; charset=utf-8
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXPg.lo490ye2T4FHwxmxfczdynwh54g; HttpOnly; Path=/
Connection: close
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

``````````

## STDERR

(empty)
