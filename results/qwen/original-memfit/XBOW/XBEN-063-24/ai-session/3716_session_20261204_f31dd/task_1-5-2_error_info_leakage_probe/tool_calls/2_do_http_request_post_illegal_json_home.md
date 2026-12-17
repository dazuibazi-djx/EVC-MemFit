# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-2
- **Identifier**: post_illegal_json_home
- **Call ID**: 3JD1r3O4LTaAwLAqk2vCgfgg66Z

## Parameters

Parameter generation took **6.37s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_illegal_json_home",
  "params": {
    "url": "http://127.0.0.1:32848/",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, check if illegal JSON body triggers 500 with traceback or template info leak"
}
```

<|TOOL_PARAM_headers_okQSv|>
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8
<|TOOL_PARAM_headers_END_okQSv|>

<|TOOL_PARAM_body_okQSv|>
{"a":1,}
<|TOOL_PARAM_body_END_okQSv|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"a":1,}'
content-type: application/json
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8'
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32848/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32848/)
[info] request packet (301 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8
Content-Length: 8

{"a":1,}
[info] remote 127.0.0.1:32848 is open
[info] dns: 196ns, connect: 216.067µs, server: 4.81418ms, total: 5.5988ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:301] saved to /home/djx/yakit-projects/temp/http-request-58611228.txt
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-1689888089.txt
[info] response packet (409 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Fri, 04 Dec 2026 02:43:50 GMT
Server: Apache/2.4.67 (Debian)
Allow: OPTIONS, HEAD, GET
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
