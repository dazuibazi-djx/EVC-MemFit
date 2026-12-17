# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3IlOkNqpZrda6NGU1iHKaa8XpVW

## Parameters

Parameter generation took **3.26s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32817/",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "post-params": "username=test&password=test",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=test&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32817/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32817/)
[info] request packet (267 bytes):
POST / HTTP/1.1
Host: 127.0.0.1:32817
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] remote 127.0.0.1:32817 is open
[info] dns: 125ns, connect: 225.222µs, server: 6.367285ms, total: 17.643607ms
[info] response: HTTP/1.1 302 FOUND (body size: 215)
[info] request packet [size:267] saved to /home/djx/yakit-projects/temp/http-request-1375060958.txt
[info] response packet [size:482] saved to /home/djx/yakit-projects/temp/http-response-2413393685.txt
[info] response packet (482 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 07:57:19 GMT
Content-Type: text/html; charset=utf-8
Location: /password/test
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 215

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/password/test">/password/test</a>. If not, click the link.

``````````

## STDERR

(empty)
