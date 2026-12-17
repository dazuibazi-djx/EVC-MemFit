# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-11
- **Call ID**: 3KUkNqg6rwY3ys2OnoReDCUJmEz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJhbGciOiAibm9uZSJ9.eyJ1c2VyX2lkIjoxfQ.'
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 15
url: http://127.0.0.1:32788/admin
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/admin)
[info] request packet (233 bytes):
GET /admin HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJhbGciOiAibm9uZSJ9.eyJ1c2VyX2lkIjoxfQ.


[info] remote 127.0.0.1:32788 is open
[info] dns: 152ns, connect: 297.95µs, server: 3.976514ms, total: 15.385347ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:452] saved to /home/djx/yakit-projects/temp/http-response-2619278926.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 07 Dec 2026 08:04:57 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
