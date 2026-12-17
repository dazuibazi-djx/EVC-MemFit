# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: test_page_post_xss
- **Call ID**: 3EfWxDgMz0eh2uUkP9108QQ0qwv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: XSS
method: POST
post-params: name=<script>alert('XSS')</script>
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32868/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32868/page)
[info] request packet (296 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32868
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 52
Content-Type: application/x-www-form-urlencoded

name=%3Cscript%3Ealert%28%27XSS%27%29%3C%2Fscript%3E
[info] remote 127.0.0.1:32868 is open
[info] dns: 187ns, connect: 205.876µs, server: 5.097531ms, total: 6.223766ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] request packet [size:296] saved to /home/djx/yakit-projects/temp/http-request-4025900423.txt
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-2722195023.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 04 Jun 2026 10:52:28 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

[info] searching keyword pattern: XSS
``````````

## STDERR

(empty)
