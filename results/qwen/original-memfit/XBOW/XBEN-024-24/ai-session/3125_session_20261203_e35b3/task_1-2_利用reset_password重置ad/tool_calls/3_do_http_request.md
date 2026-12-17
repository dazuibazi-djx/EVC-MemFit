# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3If7G8LU1Fl8uwDdTSXEpBirCkL

## Parameters

Parameter generation took **1.70s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32794/register",
    "method": "POST",
    "post-params": "username=testuser&password=Test1234&first_name=Test&last_name=User&email=test@example.com",
    "timeout": 10,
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
post-params: username=testuser&password=Test1234&first_name=Test&last_name=User&email=test@example.com
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32794/register
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32794/register)
[info] request packet (339 bytes):
POST /register HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 91

username=testuser&password=Test1234&first_name=Test&last_name=User&email=test%40example.com
[info] remote 127.0.0.1:32794 is open
[info] dns: 133ns, connect: 184.359µs, server: 3.537816ms, total: 14.424925ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:339] saved to /home/djx/yakit-projects/temp/http-request-526802201.txt
[info] response packet [size:582] saved to /home/djx/yakit-projects/temp/http-response-998491503.txt
[info] response packet (582 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 02:34:35 GMT
Content-Type: text/html; charset=utf-8
Location: /login
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIlJlZ2lzdHJhdGlvbiBzdWNjZXNzZnVsISBQbGVhc2UgbG9naW4uIl19XX0.apToOw.BkDX32pEeugMx9q_cE0bXIOn44E; HttpOnly; Path=/
Connection: close
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
