# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3If1XWqW6mHnmkFYiRePfHY3HYu

## Parameters

Parameter generation took **4.90s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32793/login",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "post-params": "username=test&password=test",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32793/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32793 is open
[info] dns: 434ns, connect: 230.655µs, server: 6.39837ms, total: 17.454005ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-1163276087.txt
[info] response packet [size:562] saved to /home/djx/yakit-projects/temp/http-response-3585709333.txt
[info] response packet (562 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 01:47:41 GMT
Content-Type: text/html; charset=utf-8
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA; HttpOnly; Path=/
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
