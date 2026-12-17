# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: post_page_form_submit
- **Call ID**: 3Kl4xYvI4qnueU6qB1e7jPiqLXO

## Parameters

Parameter generation took **2.22s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_page_form_submit",
  "params": {
    "url": "http://127.0.0.1:32831/page",
    "method": "POST",
    "post-params": "name=test123",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~3s, success when response shows whether POST submission differs from GET reflection or reveals additional input processing logic"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=test123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32831/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/page)
[info] request packet (256 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 12
Content-Type: application/x-www-form-urlencoded

name=test123
[info] remote 127.0.0.1:32831 is open
[info] dns: 85ns, connect: 147.546µs, server: 3.403635ms, total: 4.466762ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] request packet [size:256] saved to /home/djx/yakit-projects/temp/http-request-3537006408.txt
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-980038512.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 02:51:18 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
