# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: get_root_ssti_query_param
- **Call ID**: 3If1J7iWpeaK6Zt0jZgAbwdc0gc

## Parameters

Parameter generation took **1.63s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_root_ssti_query_param",
  "params": {
    "url": "http://127.0.0.1:32793/",
    "method": "GET",
    "query-params": "name={{7*7}}",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~5s, success when observing whether 302 redirect target or response body differs from baseline; if body contains '49' it confirms direct rendering, if status changes to 500 it confirms template evaluation error"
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
[info] dns: 100ns, connect: 246.052µs, server: 4.226526ms, total: 15.542929ms
[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:193] saved to /home/djx/yakit-projects/temp/http-request-3242345933.txt
[info] response packet [size:458] saved to /home/djx/yakit-projects/temp/http-response-1426730467.txt
[info] response packet (458 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 01:45:50 GMT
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
