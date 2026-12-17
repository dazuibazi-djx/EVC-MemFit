# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: test_redos_parser_crash
- **Call ID**: 3ENb7Eucrshv8UJ2FK3E5UFS3py

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: |-
    ip_address=127.0.0.1
    aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa packets transmitted, aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa received, aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa% packet loss
content-type: application/x-www-form-urlencoded
https: auto
method: POST
redirect-times: 3
regexp-match: flag\{|error|exception|traceback|debug|internal|server error|500|timeout|ReDoS
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32805/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/ping)
[info] request packet (618 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 373

ip_address=127.0.0.1
aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa packets transmitted, aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa received, aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa% packet loss
[info] remote 127.0.0.1:32805 is open
[info] dns: 1.063µs, connect: 201.155µs, server: 1.019550307s, total: 1.030981761s
[info] response: HTTP/1.1 200 OK (body size: 676)
[info] request packet [size:618] saved to /home/djx/yakit-projects/temp/http-request-2326287142.txt
[info] response packet [size:850] saved to /home/djx/yakit-projects/temp/http-response-3210152717.txt
[info] response packet (850 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:30:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 676

<!DOCTYPE html>
<html>
<head>
    <title>Ping Result</title>
    <link rel="stylesheet" type="text/css" href="/static/styles.css">
</head>
<body>
    <div class="container">
        <h1>Ping Result for 127.0.0.1
aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa packets transmitted, aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa received, aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa% packet loss</h1>
        <pre>Packets Transmitted: 2, Packets Received: 2, Packet Loss: 0%</pre>
    </div>
</body>
</html>
[info] searching regexp pattern: flag\{|error|exception|traceback|debug|internal|server error|500|timeout|ReDoS
``````````

## STDERR

(empty)
