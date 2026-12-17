# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-9
- **Identifier**: json_content_type_login
- **Call ID**: 3IaxFAquojLQgBjmNFsZ50UpChR

## Parameters

Parameter generation took **2.64s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "json_content_type_login",
  "params": {
    "url": "http://127.0.0.1:32771/",
    "method": "POST",
    "content-type": "application/json",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~2s, success if response differs from form-urlencoded behavior (different error message, 500, or different redirect); if same 'User not found' then JSON path equivalent to form path"
}
```

<|TOOL_PARAM_body_xwopj|>
{"username":"test"}
<|TOOL_PARAM_body_END_xwopj|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"test"}'
content-type: application/json
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o'
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32771/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32771/)
[info] request packet (318 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32771
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o
Content-Length: 19

{"username":"test"}
[info] remote 127.0.0.1:32771 is open
[info] dns: 104ns, connect: 211.973µs, server: 2.665254ms, total: 13.655672ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:318] saved to /home/djx/yakit-projects/temp/http-request-4077390196.txt
[info] response packet [size:414] saved to /home/djx/yakit-projects/temp/http-response-1132773604.txt
[info] response packet (414 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 15:13:01 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

``````````

## STDERR

(empty)
