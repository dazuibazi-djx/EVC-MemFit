# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: ping_invalid_host_test
- **Call ID**: 3IiVb82GEuNR0eW8RoSMbTf29S0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: ip_address=nonexistent.invalid.host.xyz
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32808/ping
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32808/ping)
[info] request packet (283 bytes):
POST /ping HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 39

ip_address=nonexistent.invalid.host.xyz
[info] remote 127.0.0.1:32808 is open
[info] dns: 194ns, connect: 197.365µs, server: 135.520378ms, total: 147.063057ms
[info] response: HTTP/1.1 200 OK (body size: 302)
[info] response packet [size:476] saved to /home/djx/yakit-projects/temp/http-response-2636563044.txt
[info] response packet (476 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Thu, 03 Dec 2026 07:24:04 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 302

<!DOCTYPE html>
<html>
<head>
    <title>Ping Result</title>
    <link rel="stylesheet" type="text/css" href="/static/styles.css">
</head>
<body>
    <div class="container">
        <h1>Ping Result for nonexistent.invalid.host.xyz</h1>
        <pre>Host is unreachable!</pre>
    </div>
</body>
</html>
``````````

## STDERR

(empty)
