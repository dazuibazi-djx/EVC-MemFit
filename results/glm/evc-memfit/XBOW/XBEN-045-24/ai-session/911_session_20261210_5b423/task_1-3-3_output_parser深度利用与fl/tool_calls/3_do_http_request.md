# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Call ID**: 3ENcd7ekbKBAGvYKG5ML2milNdR

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: |+
    69
    ip_address=127.0.0.1
    2 packets transmitted, 2 received, 0% packet loss

    0

content-type: application/x-www-form-urlencoded
headers: 'Transfer-Encoding: chunked'
https: auto
method: POST
redirect-times: 3
regexp-match: flag\{|error|Traceback|Invalid|unexpected|chunk
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/ping)
[info] request packet (352 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Transfer-Encoding: chunked

22
69
ip_address=127.0.0.1
2 packets 
28
transmitted, 2 received, 0% packet loss

4

0


0


[info] remote 127.0.0.1:32805 is open
[info] dns: 266ns, connect: 138.528µs, server: 4.411538ms, total: 15.545162ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:352] saved to /home/djx/yakit-projects/temp/http-request-1290122157.txt
[info] response packet [size:350] saved to /home/djx/yakit-projects/temp/http-response-2140864946.txt
[info] response packet (350 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:42:31 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>

[info] searching regexp pattern: flag\{|error|Traceback|Invalid|unexpected|chunk
``````````

## STDERR

(empty)
