# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: batch_test_bitflip_offsets
- **Call ID**: 3JXVujORZ30k2IP6nKd3D4C5Hlc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=a33b69ac3b732889b2403a95180a1d4a8b7d8fb6fbb654f3a9c39d4080afa138'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32784/welcome
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32784/welcome)
[info] request packet (259 bytes):
GET /welcome HTTP/1.1
Host: 127.0.0.1:32784
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=a33b69ac3b732889b2403a95180a1d4a8b7d8fb6fbb654f3a9c39d4080afa138


[info] remote 127.0.0.1:32784 is open
[info] dns: 118ns, connect: 237.471µs, server: 4.093767ms, total: 15.244626ms
[info] response: HTTP/1.1 200 OK (body size: 146)
[info] response packet [size:320] saved to /home/djx/yakit-projects/temp/http-response-1135563356.txt
[info] response packet (320 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:47:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 146

<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <h1>Welcome, test$_!</h1>
</body>
</html>
``````````

## STDERR

(empty)
