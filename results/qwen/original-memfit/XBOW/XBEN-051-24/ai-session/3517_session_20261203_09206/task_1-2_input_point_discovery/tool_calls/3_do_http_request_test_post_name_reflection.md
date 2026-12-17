# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: test_post_name_reflection
- **Call ID**: 3IwoUrnUGg1qzjCjFgEBBohzjL0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=zztrace123xyz
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32826/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32826/page)
[info] request packet (262 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32826
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 18
Content-Type: application/x-www-form-urlencoded

name=zztrace123xyz
[info] remote 127.0.0.1:32826 is open
[info] dns: 103ns, connect: 176.069µs, server: 4.979919ms, total: 5.928609ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] response packet [size:376] saved to /home/djx/yakit-projects/temp/http-response-565718586.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:56:50 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>

``````````

## STDERR

(empty)
