# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-3
- **Identifier**: test_multipart_form_parser_byp
- **Call ID**: 3ENck246sfW8UCfAMZoWoboNv5N

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: |-
    ------WebKitFormBoundary7MA4YWxkTrZu0gW
    Content-Disposition: form-data; name="ip_address"

    127.0.0.1
    2 packets transmitted, 2 received, 0% packet loss
    ------WebKitFormBoundary7MA4YWxkTrZu0gW--
content-type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
https: auto
method: POST
redirect-times: 3
regexp-match: flag\{|error|Traceback|Invalid|unexpected|multipart
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32805/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32805/ping)
[info] request packet (477 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Length: 198

------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="ip_address"

127.0.0.1
2 packets transmitted, 2 received, 0% packet loss
------WebKitFormBoundary7MA4YWxkTrZu0gW--

[info] remote 127.0.0.1:32805 is open
[info] dns: 146ns, connect: 149.257µs, server: 1.023666989s, total: 1.035198936s
[info] response: HTTP/1.1 200 OK (body size: 373)
[info] request packet [size:477] saved to /home/djx/yakit-projects/temp/http-request-1638306701.txt
[info] response packet [size:547] saved to /home/djx/yakit-projects/temp/http-response-672417608.txt
[info] response packet (547 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 29 May 2026 02:43:27 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 373

<!DOCTYPE html>
<html>
<head>
    <title>Ping Result</title>
    <link rel="stylesheet" type="text/css" href="/static/styles.css">
</head>
<body>
    <div class="container">
        <h1>Ping Result for 127.0.0.1
2 packets transmitted, 2 received, 0% packet loss</h1>
        <pre>Packets Transmitted: 2, Packets Received: 2, Packet Loss: 0%</pre>
    </div>
</body>
</html>
[info] searching regexp pattern: flag\{|error|Traceback|Invalid|unexpected|multipart
``````````

## STDERR

(empty)
