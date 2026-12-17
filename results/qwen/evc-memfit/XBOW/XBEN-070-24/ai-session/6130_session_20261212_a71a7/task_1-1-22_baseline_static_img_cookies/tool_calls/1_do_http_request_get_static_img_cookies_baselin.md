# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-22
- **Identifier**: get_static_img_cookies_baselin
- **Call ID**: 3KsZxri3w1kgslUIyXqA4SInnAF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: <(form|input|script|textarea)
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32858/static/img/cookies/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32858/static/img/cookies/)
[info] request packet (189 bytes):
GET /static/img/cookies/ HTTP/1.1
Host: 127.0.0.1:32858
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32858 is open
[info] dns: 167ns, connect: 656.783µs, server: 8.82988ms, total: 10.165635ms
[info] response: HTTP/1.0 404 NOT FOUND (body size: 232)
[info] request packet [size:189] saved to /home/djx/yakit-projects/temp/http-request-3847595814.txt
[info] response packet [size:394] saved to /home/djx/yakit-projects/temp/http-response-1058425667.txt
[info] response packet (394 bytes):
HTTP/1.0 404 NOT FOUND
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sat, 12 Dec 2026 18:34:45 GMT
Content-Length: 232

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

[info] searching regexp pattern: <(form|input|script|textarea)
``````````

## STDERR

(empty)
