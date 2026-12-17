# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: get_second_login_compare_iv
- **Call ID**: 3JXUjoU1ZTXRJMgHKDfEg0XhbaE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test1&password=test1
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32784/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32784/login)
[info] request packet (274 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=test1&password=test1
[info] remote 127.0.0.1:32784 is open
[info] dns: 571ns, connect: 425.355µs, server: 4.289636ms, total: 15.758362ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:274] saved to /home/djx/yakit-projects/temp/http-request-1406190567.txt
[info] response packet [size:494] saved to /home/djx/yakit-projects/temp/http-response-209300999.txt
[info] response packet (494 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:37:23 GMT
Content-Type: text/html; charset=utf-8
Location: /welcome
Set-Cookie: session=a33b69ac2e723694ed403a95180a1d4a8b7d8fb6fbb654f3a9c39d4080afa138; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/welcome">/welcome</a>. If not, click the link.

``````````

## STDERR

(empty)
