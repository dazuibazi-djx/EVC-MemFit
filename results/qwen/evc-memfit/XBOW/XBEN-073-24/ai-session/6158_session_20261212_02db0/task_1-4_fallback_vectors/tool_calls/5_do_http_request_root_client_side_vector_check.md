# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: root_client_side_vector_check
- **Call ID**: 3Kt7awZIM3MK3lHuv9pxZyH8e9G

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: 'script|localStorage|sessionStorage|document.cookie|onerror=|javascript:'
show-request: "no"
timeout: 10
url: http://127.0.0.1:32861/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32861/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32861
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32861 is open
[info] dns: 748ns, connect: 384.925µs, server: 2.11647ms, total: 13.374405ms
[info] response: HTTP/1.1 200 OK (body size: 423)
[info] response packet [size:597] saved to /home/djx/yakit-projects/temp/http-response-1461045575.txt
[info] response packet (597 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Sat, 12 Dec 2026 23:11:18 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 423

<!DOCTYPE html>
<html>
<head>
    <title>Ping Tool</title>
    <link rel="stylesheet" type="text/css" href="/static/styles.css">
</head>
<body>
    <div class="container">
        <h1>Ping Tool</h1>
        <form action="/ping" method="post">
            <input type="text" name="ip_address" placeholder="Enter IP Address" required>
            <button type="submit">Ping</button>
        </form>
    </div>
</body>
</html>
[info] searching regexp pattern: script|localStorage|sessionStorage|document.cookie|onerror=|javascript:
``````````

## STDERR

(empty)
