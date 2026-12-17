# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: try_empty_captcha_post
- **Call ID**: 3JXQ6dV0SWQGi4FJnGUzkbVemu0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: csrf_token=&username=testuser1&captcha=
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32782/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32782/)
[info] request packet (279 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32782
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 39

csrf_token=&username=testuser1&captcha=
[info] remote 127.0.0.1:32782 is open
[info] dns: 123ns, connect: 164.931µs, server: 12.108715ms, total: 12.629247ms
[info] response: HTTP/1.1 500 INTERNAL SERVER ERROR (body size: 265)
[info] response packet [size:623] saved to /home/djx/yakit-projects/temp/http-response-4038849991.txt
[info] response packet (623 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/2.2.3 Python/3.8.20
Date: Fri, 04 Dec 2026 07:59:18 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJjc3JmX3Rva2VuIjoiZjBjYmMzZmY5ZDRjYjgzNmMyMWI2NDgzM2NjOWQ1OGE4ZjYyNGFjYyJ9.aq5A1g.E3p08hlLKwEtXxsRDBVS4_AYz0c; HttpOnly; Path=/
Connection: close
Content-Length: 265

<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>

``````````

## STDERR

(empty)
