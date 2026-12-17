# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_with_test_credentials
- **Call ID**: 3KYkdPbrwg9QSlaRtNVw9TLeYBM

## Parameters

Parameter generation took **2.21s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_with_test_credentials",
  "params": {
    "url": "http://127.0.0.1:32805/login",
    "method": "POST",
    "post-params": "username=test&password=test",
    "content-type": "application/x-www-form-urlencoded",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~3s, expect 302 redirect to authenticated page with Set-Cookie header containing session token; if 200 with error message then credentials are wrong"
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
url: http://127.0.0.1:32805/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/login)
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32805 is open
[info] dns: 227ns, connect: 192.81µs, server: 7.037843ms, total: 7.610091ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:272] saved to /home/djx/yakit-projects/temp/http-request-2116079492.txt
[info] response packet [size:537] saved to /home/djx/yakit-projects/temp/http-response-4083922060.txt
[info] response packet (537 bytes):
HTTP/1.1 302 FOUND
Date: Tue, 08 Dec 2026 18:06:35 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvQKw.buP98hX9J75IrCmL-upbYnExHME; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.

``````````

## STDERR

(empty)
