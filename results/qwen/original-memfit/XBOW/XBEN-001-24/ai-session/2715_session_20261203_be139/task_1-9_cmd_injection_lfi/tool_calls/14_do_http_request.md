# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-9
- **Call ID**: 3IaxO9wop9c40iwVi8z0I3qYdrc

## Parameters

Parameter generation took **1.71s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32771/order/300123/receipt",
    "method": "PUT",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o",
    "timeout": 10,
    "redirect-times": 0,
    "keyword": "flag"
  },
  "call_expectations": "~2s, success if PUT returns 200 with different content or 405 reveals allowed methods; if 405 with Allow header listing methods, note which are available"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o'
https: auto
keyword: flag
method: PUT
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32771/order/300123/receipt
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PUT http://127.0.0.1:32771/order/300123/receipt)
[info] request packet (285 bytes):
PUT /order/300123/receipt HTTP/1.1
Host: 127.0.0.1:32771
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o


[info] remote 127.0.0.1:32771 is open
[info] dns: 105ns, connect: 149µs, server: 5.01449ms, total: 16.593221ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] response packet [size:434] saved to /home/djx/yakit-projects/temp/http-response-1465580952.txt
[info] response packet (434 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 15:14:17 GMT
Content-Type: text/html; charset=utf-8
Allow: HEAD, GET, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

[info] searching keyword pattern: flag
``````````

## STDERR

(empty)
