# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Call ID**: 3IgSVVhH3nP6e2NwVtQjub2aDKD

## Parameters

Parameter generation took **11.91s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32803/convert",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_body_D7O4i|>
{"data":"test"}
<|TOOL_PARAM_body_END_D7O4i|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"data":"test"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32803/convert
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32803/convert)
[info] request packet (245 bytes):
POST /convert HTTP/1.1
Host: 127.0.0.1:32803
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 15

{"data":"test"}
[info] remote 127.0.0.1:32803 is open
[info] dns: 174ns, connect: 200.261µs, server: 5.593773ms, total: 17.227461ms
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:245] saved to /home/djx/yakit-projects/temp/http-request-1186394922.txt
[info] response packet [size:570] saved to /home/djx/yakit-projects/temp/http-response-3174356779.txt
[info] response packet (570 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 13:59:19 GMT
Content-Type: text/html; charset=utf-8
Location: /
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsibWVzc2FnZSIsIkVpdGhlciBVUkwgb3IgTWFya2Rvd24gdGV4dCBpcyByZXF1aXJlZCEiXX1dfQ.apWItw.sZfrNujRVFbWq7OR5ONIuztpZhQ; HttpOnly; Path=/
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
