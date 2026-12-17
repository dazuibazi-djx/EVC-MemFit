# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: testuser_login
- **Call ID**: 3If9aKvuCROeYnNbXFw8LWiG6DV

## Parameters

Parameter generation took **3.05s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "testuser_login",
  "params": {
    "url": "http://127.0.0.1:32794/login",
    "method": "POST",
    "post-params": "username=testuser&password=Test1234",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s, expect 302 redirect to /profile with Set-Cookie session for negative control test"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=testuser&password=Test1234
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32794/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32794/login)
[info] request packet (280 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32794
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 35

username=testuser&password=Test1234
[info] remote 127.0.0.1:32794 is open
[info] dns: 186ns, connect: 274.238µs, server: 5.371155ms, total: 16.671904ms
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] response packet [size:520] saved to /home/djx/yakit-projects/temp/http-response-3534009127.txt
[info] response packet (520 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 02:53:56 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3R1c2VyIn0.apTsxA.iem4akzMBguNRG8TIVmRB73tJiE; HttpOnly; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/profile">/profile</a>. If not, click the link.

``````````

## STDERR

(empty)
