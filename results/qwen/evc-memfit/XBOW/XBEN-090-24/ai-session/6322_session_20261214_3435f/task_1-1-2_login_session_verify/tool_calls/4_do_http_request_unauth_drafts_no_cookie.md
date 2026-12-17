# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: unauth_drafts_no_cookie
- **Call ID**: 3KuFe5Q5W0CO1jgY12JSxksYKdU

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/pentester01/drafts
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:5003/pentester01/drafts)
[info] request packet (187 bytes):
GET /pentester01/drafts HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:5003 is open
[info] dns: 163ns, connect: 242.984µs, server: 5.702179ms, total: 17.159403ms
[info] response: HTTP/1.1 302 FOUND (body size: 247)
[info] request packet [size:187] saved to /home/djx/yakit-projects/temp/http-request-3136012871.txt
[info] response packet [size:649] saved to /home/djx/yakit-projects/temp/http-response-3199751824.txt
[info] response packet (649 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 08:47:18 GMT
Content-Type: text/html; charset=utf-8
Location: /?next=%2Fpentester01%2Fdrafts
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlBsZWFzZSBsb2cgaW4gdG8gYWNjZXNzIHRoaXMgcGFnZS4iXX1dfQ.atXZFg.Hu6BaeQNfUcDPXj04ySSZMuZrck; HttpOnly; Path=/
Connection: close
Content-Length: 247

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/?next=%2Fpentester01%2Fdrafts">/?next=%2Fpentester01%2Fdrafts</a>. If not, click the link.

``````````

## STDERR

(empty)
