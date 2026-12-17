# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_allowed_hosts_variants
- **Call ID**: 3EQuEoGdaEWezMx40iRfKNO3ltI

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Host: localhost:32816
    Referer: http://127.0.0.1:32816/
    X-Context: check
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)(flag\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32816/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32816/)
[info] request packet (222 bytes):
GET / HTTP/1.1
Host: localhost:32816
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: http://127.0.0.1:32816/
X-Context: check


[info] remote 127.0.0.1:32816 is open
[info] dns: 50.791µs, connect: 210.775µs, server: 3.923586ms, total: 4.65698ms
[info] response: HTTP/1.1 200 OK (body size: 425)
[info] request packet [size:222] saved to /home/djx/yakit-projects/temp/http-request-3806053507.txt
[info] response packet [size:667] saved to /home/djx/yakit-projects/temp/http-response-604495280.txt
[info] response packet (667 bytes):
HTTP/1.1 200 OK
Date: Sat, 30 May 2026 06:36:45 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Content-Length: 425

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>SSTI Demo</title>
</head>
<body>
    <h1>SSTI Demo</h1>
    <form action="/greet/" method="get">
        <label for="name">Enter your name:</label>
        <input type="text" id="name" name="name">
        <button type="submit">Greet</button>
    </form>
</body>
</html>


[info] searching regexp pattern: (?i)(flag\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})
``````````

## STDERR

(empty)
