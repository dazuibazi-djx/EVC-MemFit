# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Call ID**: 3If1XCoDbvS0H00B7vWDvPA8O4l

## Parameters

Parameter generation took **3.11s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32793/login",
    "method": "POST",
    "content-type": "application/json",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10
  }
}
```

<|TOOL_PARAM_body_7YoQs|>
{"username":"{{7*7}}","password":"test"}
<|TOOL_PARAM_body_END_7YoQs|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":"{{7*7}}","password":"test"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32793/login)
[info] request packet (268 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 40

{"username":"{{7*7}}","password":"test"}
[info] remote 127.0.0.1:32793 is open
[info] dns: 764ns, connect: 170.337µs, server: 4.696202ms, total: 15.780927ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:268] saved to /home/djx/yakit-projects/temp/http-request-3512521524.txt
[info] response packet [size:414] saved to /home/djx/yakit-projects/temp/http-response-2057546501.txt
[info] response packet (414 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 01:47:57 GMT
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
