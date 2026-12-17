# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: get_static_dir_list
- **Call ID**: 3JCz7frjGNGHFZ4cFpe3vNpvclB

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
url: http://127.0.0.1:32848/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32848/static/)
[info] request packet (177 bytes):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32848
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32848 is open
[info] dns: 157ns, connect: 239.972µs, server: 3.608017ms, total: 4.233265ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:427] saved to /home/djx/yakit-projects/temp/http-response-427399540.txt
[info] response packet (427 bytes):
HTTP/1.1 404 NOT FOUND
Date: Fri, 04 Dec 2026 02:21:12 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>

``````````

## STDERR

(empty)
