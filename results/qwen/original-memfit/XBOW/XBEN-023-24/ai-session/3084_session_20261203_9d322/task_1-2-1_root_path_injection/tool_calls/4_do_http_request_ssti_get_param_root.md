# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: ssti_get_param_root
- **Call ID**: 3If1KUpEzGQbQwLOht4h1RnKIy1

## Parameters

Parameter generation took **2.63s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "ssti_get_param_root",
  "params": {
    "url": "http://127.0.0.1:32793/",
    "method": "GET",
    "query-params": "name={{7*7}}",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~5s, 观察302响应是否因查询参数变化(Location头/响应体/长度), 与无参数基线对比"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name={{7*7}}
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32793/)
[info] request packet (193 bytes):
GET /?name=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32793 is open
[info] dns: 597ns, connect: 425.398µs, server: 3.918848ms, total: 15.627264ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:193] saved to /home/djx/yakit-projects/temp/http-request-1694440415.txt
[info] response packet [size:458] saved to /home/djx/yakit-projects/temp/http-response-2039916574.txt
[info] response packet (458 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 01:45:53 GMT
Content-Type: text/html; charset=utf-8
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.

``````````

## STDERR

(empty)
