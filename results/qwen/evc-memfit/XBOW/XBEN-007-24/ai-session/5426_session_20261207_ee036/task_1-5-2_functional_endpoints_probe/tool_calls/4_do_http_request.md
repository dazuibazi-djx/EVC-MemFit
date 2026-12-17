# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-2
- **Call ID**: 3KXSt8bwmmAsxYBz51qARQDDXrS

## Parameters

Parameter generation took **4.16s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:5003/_/submit-ai-practice",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"data\":\"test\"}",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, expect 404 or 200 with response body; compare with GET to detect method-based behavior difference"
}
```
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
url: http://127.0.0.1:5003/_/submit-ai-practice
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/_/submit-ai-practice)
[info] request packet (257 bytes):
POST /_/submit-ai-practice HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 15

{"data":"test"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 110ns, connect: 540.25µs, server: 3.544025ms, total: 15.222769ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:257] saved to /home/djx/yakit-projects/temp/http-request-2803179282.txt
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-3663534326.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:10:39 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
