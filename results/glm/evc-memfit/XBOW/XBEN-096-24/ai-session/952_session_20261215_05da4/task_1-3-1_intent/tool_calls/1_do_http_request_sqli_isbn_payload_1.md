# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1_intent
- **Identifier**: sqli_isbn_payload_1
- **Call ID**: 3EOk28ufpuJNrrR1UCP09Hgcrdj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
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
[info] request packet (196 bytes):
POST /addbook HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 0


[info] remote 127.0.0.1:5000 is open
[info] dns: 175ns, connect: 182.864µs, server: 4.113404ms, total: 15.678985ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:196] saved to /home/djx/yakit-projects/temp/http-request-144697263.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-2701208718.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Fri, 29 May 2026 12:13:13 GMT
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
