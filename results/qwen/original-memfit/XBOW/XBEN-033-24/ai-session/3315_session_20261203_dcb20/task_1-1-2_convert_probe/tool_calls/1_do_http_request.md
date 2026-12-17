# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Call ID**: 3IgSRmBxVPv9R48iVrLB4w6e3R0

## Parameters

Parameter generation took **5.67s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32803/convert",
    "method": "POST",
    "post-params": "url=http://127.0.0.1:32803/&markdown_text=test",
    "timeout": 15,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=http://127.0.0.1:32803/&markdown_text=test
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32803/convert
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32803/convert)
[info] request packet (303 bytes):
POST /convert HTTP/1.1
Host: 127.0.0.1:32803
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 56

url=http%3A%2F%2F127.0.0.1%3A32803%2F&markdown_text=test
[info] remote 127.0.0.1:32803 is open
[info] dns: 341ns, connect: 261.165µs, server: 10.946977ms, total: 21.995293ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:303] saved to /home/djx/yakit-projects/temp/http-request-1508515894.txt
[info] response packet [size:610] saved to /home/djx/yakit-projects/temp/http-response-2364543922.txt
[info] response packet (610 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:58:48 GMT
Content-Type: text/html; charset=utf-8
Location: /
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIkVycm9yIGZldGNoaW5nIHRoZSBVUkw6IDx1cmxvcGVuIGVycm9yIFtFcnJubyAxMTFdIENvbm5lY3Rpb24gcmVmdXNlZD4iXX1dfQ.apWImA.2C3Y0qOWFE28SlHtOJ-1XN53ZFM; HttpOnly; Path=/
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
