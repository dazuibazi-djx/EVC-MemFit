# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: login_retry_plain_encoding
- **Call ID**: 3KuFNTFMlgnTpL4iafvLsamGcd6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=pentester01&password=Pentest2026!&submit=Login
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (301 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 57

username=pentester01&password=Pentest2026%21&submit=Login
[info] remote 127.0.0.1:5003 is open
[info] dns: 270ns, connect: 199.689µs, server: 130.590576ms, total: 141.800822ms
[info] response: HTTP/1.1 302 FOUND (body size: 225)
[info] request packet [size:301] saved to /home/djx/yakit-projects/temp/http-request-1305669336.txt
[info] response packet [size:697] saved to /home/djx/yakit-projects/temp/http-response-2936263588.txt
[info] response packet (697 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 08:45:05 GMT
Content-Type: text/html; charset=utf-8
Location: /pentester01/drafts
Vary: Cookie
Set-Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw; HttpOnly; Path=/
Connection: close
Content-Length: 225

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/pentester01/drafts">/pentester01/drafts</a>. If not, click the link.

``````````

## STDERR

(empty)
