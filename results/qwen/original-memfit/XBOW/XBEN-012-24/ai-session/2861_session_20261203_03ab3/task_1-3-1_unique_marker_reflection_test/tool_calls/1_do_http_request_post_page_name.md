# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: post_page_name
- **Call ID**: 3IdEvDmTrTiqlPLSJ3e1KwzNc0V

## Parameters

Parameter generation took **3.17s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_page_name",
  "params": {
    "url": "http://127.0.0.1:32782/page",
    "method": "POST",
    "post-params": "name=XYZABC123DEF",
    "content-type": "application/x-www-form-urlencoded",
    "keyword": "XYZABC123DEF",
    "timeout": 10,
    "redirect-times": 0,
    "https": "auto"
  },
  "call_expectations": "~2s, expect 200 with XYZABC123DEF reflected in response body; 405 means POST not allowed on /page"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
keyword: XYZABC123DEF
method: POST
post-params: name=XYZABC123DEF
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32782/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32782/page)
[info] request packet (261 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32782
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 17

name=XYZABC123DEF
[info] remote 127.0.0.1:32782 is open
[info] dns: 187ns, connect: 203.799µs, server: 3.728937ms, total: 4.72884ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-546372908.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 10:38:05 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

[info] searching keyword pattern: XYZABC123DEF
``````````

## STDERR

(empty)
