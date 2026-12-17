# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: audit_static_resources
- **Call ID**: 3EKrX4bRaS1w7uj1GOx8xIyxudg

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
url: http://127.0.0.1:32783/static/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32783/static/)
[info] request packet (177 bytes):
GET /static/ HTTP/1.1
Host: 127.0.0.1:32783
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32783 is open
[info] dns: 149ns, connect: 124.881µs, server: 5.204045ms, total: 16.316149ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] request packet [size:177] saved to /home/djx/yakit-projects/temp/http-request-1450346157.txt
[info] response packet [size:452] saved to /home/djx/yakit-projects/temp/http-response-3492032009.txt
[info] response packet (452 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 03:15:38 GMT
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
