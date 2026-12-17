# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-13
- **Identifier**: get_logo5_white_png_baseline
- **Call ID**: 3KsYC2Tk0C3iN9ly6x8yxuyiXq4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32858/page/static/img/logo5_white.png
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32858/page/static/img/logo5_white.png)
[info] request packet (201 bytes):
GET /page/static/img/logo5_white.png HTTP/1.1
Host: 127.0.0.1:32858
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32858 is open
[info] dns: 181ns, connect: 871.668µs, server: 2.62138ms, total: 4.436667ms
[info] response: HTTP/1.0 404 NOT FOUND (body size: 232)
[info] request packet [size:201] saved to /home/djx/yakit-projects/temp/http-request-771153912.txt
[info] response packet [size:394] saved to /home/djx/yakit-projects/temp/http-response-3541740574.txt
[info] response packet (394 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sat, 12 Dec 2026 18:20:11 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
