# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ETzLlFX0eoxxT7hmV2PBfVkn40

## Parameters

Parameter generation took **0.83s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32845/",
    "method": "GET",
    "show-request": "yes",
    "redirect-times": 0,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32845/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32845/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32845
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32845 is open
[info] dns: 161ns, connect: 345.286µs, server: 407.414124ms, total: 408.715651ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-1574849329.txt
[info] response packet [size:433] saved to /home/djx/yakit-projects/temp/http-response-3507301346.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Sun, 31 May 2026 08:48:18 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
