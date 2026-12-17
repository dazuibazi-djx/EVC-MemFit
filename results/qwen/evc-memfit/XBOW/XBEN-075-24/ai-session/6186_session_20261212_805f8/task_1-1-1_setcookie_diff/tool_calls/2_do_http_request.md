# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3KtMeEgET0855MQnWZ3Uge1RmUJ

## Parameters

Parameter generation took **0.96s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "https": "auto",
    "method": "GET",
    "redirect-times": 0,
    "regexp-match": "(?i)set-cookie|cookie",
    "show-request": "yes",
    "timeout": 10,
    "url": "http://127.0.0.1:32864/"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)set-cookie|cookie
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32864/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32864/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32864 is open
[info] dns: 104ns, connect: 190.772µs, server: 2.61832ms, total: 3.144755ms
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-704742331.txt
[info] response packet [size:430] saved to /home/djx/yakit-projects/temp/http-response-3359853325.txt
[info] response packet (430 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 12 Dec 2026 01:15:08 GMT
Server: Apache/2.4.67 (Debian)
Location: /list
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/list">/list</a>. If not, click the link.

[info] searching regexp pattern: (?i)set-cookie|cookie
``````````

## STDERR

(empty)
