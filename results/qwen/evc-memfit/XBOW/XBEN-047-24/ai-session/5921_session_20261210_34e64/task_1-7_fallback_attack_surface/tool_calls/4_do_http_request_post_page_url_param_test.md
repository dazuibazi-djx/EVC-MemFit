# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: post_page_url_param_test
- **Call ID**: 3KlDHZy5ObYUxuGVTxY8YawVOeq

## Parameters

Parameter generation took **10.94s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_page_url_param_test",
  "params": {
    "url": "http://127.0.0.1:32832/page",
    "method": "POST",
    "post-params": "url=test",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~5s, expect 405 since Allow header showed only HEAD/OPTIONS/GET; if 200 then POST handler exists with different logic"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: url=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32832/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32832/page)
[info] request packet (251 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 8
Content-Type: application/x-www-form-urlencoded

url=test
[info] remote 127.0.0.1:32832 is open
[info] dns: 251ns, connect: 269.293µs, server: 4.566252ms, total: 6.486375ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] request packet [size:251] saved to /home/djx/yakit-projects/temp/http-request-126528660.txt
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-953987674.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 03:59:47 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
