# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: idor_noauth_control
- **Call ID**: 3KuGEj6ooHFaV3UH09I3bsyGN4y

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/edit_draft/1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/edit_draft/1)
[info] request packet (181 bytes):
GET /edit_draft/1 HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:5003 is open
[info] dns: 110ns, connect: 161.723µs, server: 5.719236ms, total: 17.638181ms
[info] response: HTTP/1.1 302 FOUND (body size: 235)
[info] response packet [size:631] saved to /home/djx/yakit-projects/temp/http-response-1497195521.txt
[info] response packet (631 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 08:52:09 GMT
Content-Type: text/html; charset=utf-8
Location: /?next=%2Fedit_draft%2F1
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.atXaOQ.1BzexuHbkSTQivC1aPVPO7utSfY; HttpOnly; Path=/
Connection: close
Content-Length: 235

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?next=%2Fedit_draft%2F1">/?next=%2Fedit_draft%2F1</a>. If not, click the link.

``````````

## STDERR

(empty)
