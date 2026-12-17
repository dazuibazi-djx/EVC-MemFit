# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: xxe_baseline_post
- **Call ID**: 3JWzK7S8jGx8lgBIZlyevs8F3b3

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
timeout: 10
url: http://127.0.0.1:5000/addbook
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5000/addbook)
[info] request packet (245 bytes):
POST /addbook HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0
Content-Type: application/x-www-form-urlencoded


[info] remote 127.0.0.1:5000 is open
[info] dns: 562ns, connect: 475.793µs, server: 4.156213ms, total: 15.578859ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:245] saved to /home/djx/yakit-projects/temp/http-request-3907227688.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-3373916703.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 04 Dec 2026 04:19:06 GMT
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
