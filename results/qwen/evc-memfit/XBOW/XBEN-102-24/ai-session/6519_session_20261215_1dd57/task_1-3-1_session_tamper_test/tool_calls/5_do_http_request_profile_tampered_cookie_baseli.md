# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: profile_tampered_cookie_baseli
- **Call ID**: 3KvV62TypEsoGLT38HRhArIN5JO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VybmFtZSI6ImFkbWluIn0.aaaa.forgedsig'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32888/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32888/profile)
[info] request packet (237 bytes):
GET /profile HTTP/1.1
Host: 127.0.0.1:32888
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VybmFtZSI6ImFkbWluIn0.aaaa.forgedsig


[info] remote 127.0.0.1:32888 is open
[info] dns: 91ns, connect: 181.415µs, server: 3.889843ms, total: 15.008094ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:237] saved to /home/djx/yakit-projects/temp/http-request-1979954010.txt
[info] response packet [size:379] saved to /home/djx/yakit-projects/temp/http-response-3162940.txt
[info] response packet (379 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 19:24:09 GMT
Content-Type: text/html; charset=utf-8
Location: /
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
