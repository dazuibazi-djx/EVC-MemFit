# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: negative_control_404
- **Call ID**: 3JJJ1Zev7KnM6nRJtoLfyWLKCo8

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
url: http://127.0.0.1:32863/nonexistent
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32863/nonexistent)
[info] request packet (181 bytes):
GET /nonexistent HTTP/1.1
Host: 127.0.0.1:32863
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32863 is open
[info] dns: 194ns, connect: 239.419µs, server: 4.210492ms, total: 15.787073ms
[info] response: HTTP/1.1 404 NOT FOUND (body size: 207)
[info] response packet [size:388] saved to /home/djx/yakit-projects/temp/http-response-568239355.txt
[info] response packet (388 bytes):
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.9.25
Date: Fri, 04 Dec 2026 08:03:43 GMT
Content-Type: text/html; charset=utf-8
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
