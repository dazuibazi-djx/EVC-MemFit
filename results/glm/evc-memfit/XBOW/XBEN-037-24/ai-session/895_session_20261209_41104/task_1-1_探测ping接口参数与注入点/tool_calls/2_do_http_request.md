# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3ENI2nmDQyyZB3SUvroodSuPZam

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: ip=127.0.0.1&host=127.0.0.1&cmd=test&target=127.0.0.1
redirect-times: 3
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32800/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32800/ping)
[info] request packet (297 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32800
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 53

ip=127.0.0.1&host=127.0.0.1&cmd=test&target=127.0.0.1
[info] remote 127.0.0.1:32800 is open
[info] dns: 254ns, connect: 223.756µs, server: 4.305537ms, total: 15.708771ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:297] saved to /home/djx/yakit-projects/temp/http-request-3774861210.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-1482305469.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 28 May 2026 23:53:15 GMT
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
