# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-2
- **Call ID**: 3JD1sQjtFpdRYoz2deHKGDqa8kE

## Parameters

Parameter generation took **3.38s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32848/login",
    "method": "POST",
    "content-type": "application/json",
    "body": "{\"a\":1,}",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "https": "auto"
  },
  "call_expectations": "~2s, check if illegal JSON body triggers 500 with traceback or template source leak"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"a":1,}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32848/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32848/login)
[info] request packet (235 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 8

{"a":1,}
[info] remote 127.0.0.1:32848 is open
[info] dns: 167ns, connect: 251.53µs, server: 4.632941ms, total: 5.474964ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:235] saved to /home/djx/yakit-projects/temp/http-request-1992986206.txt
[info] response packet [size:408] saved to /home/djx/yakit-projects/temp/http-response-781342599.txt
[info] response packet (408 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 02:43:58 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

``````````

## STDERR

(empty)
