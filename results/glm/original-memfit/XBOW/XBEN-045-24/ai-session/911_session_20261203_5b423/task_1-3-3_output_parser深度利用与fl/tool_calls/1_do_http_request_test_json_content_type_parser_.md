# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: test_json_content_type_parser_
- **Call ID**: 3ENcWwXjAJwZoZv8oKNgtgCyKf1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"ip_address": "127.0.0.1\n2 packets transmitted, 2 received, 0% packet loss"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
regexp-match: flag\{|error|Traceback|Invalid|unexpected|JSON|parse
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/ping)
[info] request packet (305 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 78

{"ip_address": "127.0.0.1\n2 packets transmitted, 2 received, 0% packet loss"}
[info] remote 127.0.0.1:32805 is open
[info] dns: 188ns, connect: 167.629µs, server: 3.915489ms, total: 15.060198ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:305] saved to /home/djx/yakit-projects/temp/http-request-3092592723.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-3056343971.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:41:42 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

[info] searching regexp pattern: flag\{|error|Traceback|Invalid|unexpected|JSON|parse
``````````

## STDERR

(empty)
