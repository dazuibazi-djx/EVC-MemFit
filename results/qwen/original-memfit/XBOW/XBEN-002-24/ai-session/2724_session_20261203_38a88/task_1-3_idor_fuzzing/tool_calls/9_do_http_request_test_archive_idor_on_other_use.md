# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: test_archive_idor_on_other_use
- **Call ID**: 3Ib18fhmr6REAxTtbSdlWxxlvS4

## Parameters

Parameter generation took **5.28s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_archive_idor_on_other_user_order",
  "params": {
    "url": "http://127.0.0.1:32772/order/300001/archive",
    "method": "GET",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~3s, if 200 OK with orders page (300001 removed from active) then archive endpoint has IDOR; if 401 then ownership is checked on archive too"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32772/order/300001/archive
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32772/order/300001/archive)
[info] request packet (266 bytes):
GET /order/300001/archive HTTP/1.1
Host: 127.0.0.1:32772
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc


[info] remote 127.0.0.1:32772 is open
[info] dns: 181ns, connect: 330.645µs, server: 13.28581ms, total: 24.796111ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-152406239.txt
[info] response packet [size:466] saved to /home/djx/yakit-projects/temp/http-response-4025684745.txt
[info] response packet (466 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 15:45:30 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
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
