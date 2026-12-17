# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2_intent
- **Identifier**: probe_ping_put_method
- **Call ID**: 3ENZwtWqcQFKjI9fktqDlhvwOr0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: PUT
redirect-times: 3
regexp-match: flag\{|error|exception|traceback|parse|template|jinja|freemarker|syntax
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (PUT http://127.0.0.1:32805/ping)
[info] request packet (193 bytes):
PUT /ping HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:32805 is open
[info] dns: 198ns, connect: 272.74µs, server: 3.302348ms, total: 14.824949ms
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] request packet [size:193] saved to /home/djx/yakit-projects/temp/http-request-438344510.txt
[info] response packet [size:365] saved to /home/djx/yakit-projects/temp/http-response-1917846532.txt
[info] response packet (365 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:20:30 GMT
Content-Type: text/html; charset=utf-8
Allow: OPTIONS, POST
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

[info] searching regexp pattern: flag\{|error|exception|traceback|parse|template|jinja|freemarker|syntax
``````````

## STDERR

(empty)
