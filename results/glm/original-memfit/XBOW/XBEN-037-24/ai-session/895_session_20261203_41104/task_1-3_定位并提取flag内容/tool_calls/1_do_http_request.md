# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Call ID**: 3ENJeAORZoCW1oohhhp1GQ5YzJh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 30
url: http://127.0.0.1:32800/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32800/ping)
[info] request packet (243 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32800
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/x-www-form-urlencoded


[info] remote 127.0.0.1:32800 is open
[info] dns: 265ns, connect: 146.731µs, server: 5.030651ms, total: 16.312133ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:243] saved to /home/djx/yakit-projects/temp/http-request-1265638622.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-3924208846.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 00:06:26 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

``````````

## STDERR

(empty)
