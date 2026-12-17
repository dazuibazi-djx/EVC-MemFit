# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: check_source_leak
- **Call ID**: 3KYl6WxQlGL4vu4g9idxRQPX9FZ

## Parameters

Parameter generation took **4.99s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "check_source_leak",
  "params": {
    "url": "http://127.0.0.1:32805/source",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes",
    "keyword": "import"
  },
  "call_expectations": "~3s, 200 with Python source code (import/def/render_template) indicates source leak; 404/302 means negative"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: import
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/source
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32805/source)
[info] request packet (176 bytes):
GET /source HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32805 is open
[info] dns: 306ns, connect: 267.925µs, server: 3.038607ms, total: 3.953335ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:176] saved to /home/djx/yakit-projects/temp/http-request-1751271582.txt
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-2659807789.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Tue, 08 Dec 2026 18:10:16 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching keyword pattern: import
``````````

## STDERR

(empty)
