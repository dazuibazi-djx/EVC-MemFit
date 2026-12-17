# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5-2
- **Identifier**: post_illegal_json_login
- **Call ID**: 3JD1r248zwAwlEpQzlzGBgOjMGL

## Parameters

Parameter generation took **10.25s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "post_illegal_json_login",
  "params": {
    "url": "http://127.0.0.1:32848/login",
    "method": "POST",
    "content-type": "application/json",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, success if response contains Traceback/File path or any server error detail; failure if normal HTML login page returned"
}
```

<|TOOL_PARAM_body_T7j49|>
{"username":"test","password":"test","a":1,}
<|TOOL_PARAM_body_END_T7j49|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"test","password":"test","a":1,}'
content-type: application/json
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8'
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
[info] request packet (343 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS4_g.D0GXmU7_m1n1jWuLbsYvzbRqCT8
Content-Length: 44

{"username":"test","password":"test","a":1,}
[info] remote 127.0.0.1:32848 is open
[info] dns: 181ns, connect: 211.833µs, server: 4.579896ms, total: 5.233662ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:343] saved to /home/djx/yakit-projects/temp/http-request-1516361516.txt
[info] response packet [size:408] saved to /home/djx/yakit-projects/temp/http-response-94075991.txt
[info] response packet (408 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Fri, 04 Dec 2026 02:43:53 GMT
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
