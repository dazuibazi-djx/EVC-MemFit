# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: get_xss20_css_static
- **Call ID**: 3Infr5qPbr5sTNV8QP00txMGWzz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32822/static/css/xss/xss20.css
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32822/static/css/xss/xss20.css)
[info] request packet (194 bytes):
GET /static/css/xss/xss20.css HTTP/1.1
Host: 127.0.0.1:32822
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32822 is open
[info] dns: 295ns, connect: 315.639µs, server: 3.598372ms, total: 5.431279ms
[info] response: HTTP/1.0 404 NOT FOUND (body size: 232)
[info] response packet [size:394] saved to /home/djx/yakit-projects/temp/http-response-2968470557.txt
[info] response packet (394 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 03:17:28 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
