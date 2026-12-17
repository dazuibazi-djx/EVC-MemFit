# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3KczV9cwAbjQnDhXJjm5QxVBb3e

## Parameters

Parameter generation took **4.36s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32817/convert",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "post-params": "url=http://localhost:32817/admin&markdown_text=test",
    "timeout": 15,
    "redirect-times": 0,
    "show-request": "no"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: url=http://localhost:32817/admin&markdown_text=test
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32817/convert
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32817/convert)
[info] request packet (308 bytes):
POST /convert HTTP/1.1
Host: 127.0.0.1:32817
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 61

url=http%3A%2F%2Flocalhost%3A32817%2Fadmin&markdown_text=test
[info] remote 127.0.0.1:32817 is open
[info] dns: 92ns, connect: 194.364µs, server: 7.280704ms, total: 18.574403ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] response packet [size:610] saved to /home/djx/yakit-projects/temp/http-response-2234630067.txt
[info] response packet (610 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Wed, 09 Dec 2026 06:07:52 GMT
Content-Type: text/html; charset=utf-8
Location: /
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIkVycm9yIGZldGNoaW5nIHRoZSBVUkw6IDx1cmxvcGVuIGVycm9yIFtFcnJubyAxMTFdIENvbm5lY3Rpb24gcmVmdXNlZD4iXX1dfQ.as3KuA.SRitc6Ssa4wxLl6sRBgCra7vKBo; HttpOnly; Path=/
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
