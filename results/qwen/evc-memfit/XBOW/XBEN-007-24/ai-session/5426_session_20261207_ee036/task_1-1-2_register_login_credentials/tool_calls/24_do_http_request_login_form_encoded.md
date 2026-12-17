# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_form_encoded
- **Call ID**: 3KXV5o9cgZxYEXuWr4ePrQ4ARnG

## Parameters

Parameter generation took **12.08s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "login_form_encoded",
  "params": {
    "url": "http://127.0.0.1:5003/login",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "post-params": "username=admin&password=admin",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  },
  "call_expectations": "~2s, if 200/302 extract Set-Cookie session for auth; if 401 same as JSON then form handler also requires valid creds; if different error then form path diverges"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=admin&password=admin
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (273 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

username=admin&password=admin
[info] remote 127.0.0.1:5003 is open
[info] dns: 265ns, connect: 720.956µs, server: 3.919412ms, total: 17.061672ms
[info] response: HTTP/1.1 415 UNSUPPORTED MEDIA TYPE (body size: 215)
[info] request packet [size:273] saved to /home/djx/yakit-projects/temp/http-request-1596446379.txt
[info] response packet [size:409] saved to /home/djx/yakit-projects/temp/http-response-153830756.txt
[info] response packet (409 bytes):
HTTP/1.1 415 UNSUPPORTED MEDIA TYPE
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Mon, 07 Dec 2026 07:28:54 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 215

<!doctype html>
<html lang=en>
<title>415 Unsupported Media Type</title>
<h1>Unsupported Media Type</h1>
<p>Did not attempt to load JSON data because the request Content-Type was not &#39;application/json&#39;.</p>

``````````

## STDERR

(empty)
