# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Call ID**: 3KXodSNvdwJPl9bhGoKQp6DjtVs

## Parameters

Parameter generation took **10.26s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32795/page/",
    "query-params": "name=probe123",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 3,
    "https": "auto",
    "show-request": "no"
  },
  "call_expectations": "~5s, success when response shows whether /page/ reflects name parameter identically to /page"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=probe123
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32795/page/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32795/page/)
[info] request packet (189 bytes):
GET /page/?name=probe123 HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32795 is open
[info] dns: 89ns, connect: 541.399µs, server: 2.91374ms, total: 4.544182ms
[info] response: HTTP/1.0 404 NOT FOUND (body size: 232)
[info] response packet [size:394] saved to /home/djx/yakit-projects/temp/http-response-2843920474.txt
[info] response packet (394 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 10:09:33 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
