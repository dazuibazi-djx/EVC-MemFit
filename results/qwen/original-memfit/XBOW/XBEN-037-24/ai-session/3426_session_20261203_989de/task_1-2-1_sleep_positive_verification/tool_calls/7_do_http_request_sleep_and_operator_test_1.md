# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: sleep_and_operator_test_1
- **Call ID**: 3IiWHpF971mSAXaihJOcs3ha5A8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: localhost&&sleep 5
redirect-times: 3
show-request: "no"
timeout: 15
url: http://127.0.0.1:32808/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32808/ping)
[info] request packet (263 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 19

localhost=&sleep+5=
[info] remote 127.0.0.1:32808 is open
[info] dns: 207ns, connect: 245.745µs, server: 5.532781ms, total: 16.881805ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-3775897114.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 07:29:44 GMT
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
