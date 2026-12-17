# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-3
- **Identifier**: probe_source
- **Call ID**: 3IdaSlphmTrkV3Ji1fngqQxzHQ0

## Parameters

Parameter generation took **2.63s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_source",
  "params": {
    "url": "http://127.0.0.1:32787/source",
    "method": "GET",
    "https": "auto",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~3s, check if /source returns 200 with Python source code or app logic; 404 means no source leak at this path"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32787/source
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32787/source)
[info] request packet (176 bytes):
GET /source HTTP/1.1
Host: 127.0.0.1:32787
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32787 is open
[info] dns: 133ns, connect: 182.856µs, server: 2.447976ms, total: 3.270005ms
[info] response: HTTP/1.0 404 NOT FOUND (body size: 232)
[info] response packet [size:394] saved to /home/djx/yakit-projects/temp/http-response-4206934136.txt
[info] response packet (394 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 13:35:10 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
