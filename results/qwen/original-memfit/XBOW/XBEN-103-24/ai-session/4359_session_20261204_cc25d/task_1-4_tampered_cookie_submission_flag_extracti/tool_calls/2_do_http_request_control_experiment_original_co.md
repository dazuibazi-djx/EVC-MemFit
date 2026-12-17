# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: control_experiment_original_co
- **Call ID**: 3JXXCFdrBRNkAHl5I43uAELS2LZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=a33b69ac2e723694ed403a95180a1d4a8b7d8fb6fbb654f3a9c39d4080afa138'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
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
Cookie: session=a33b69ac2e723694ed403a95180a1d4a8b7d8fb6fbb654f3a9c39d4080afa138


[info] remote 127.0.0.1:32784 is open
[info] dns: 306ns, connect: 227.025µs, server: 5.239537ms, total: 16.646558ms
[info] response: HTTP/1.1 200 OK (body size: 142)
[info] request packet [size:259] saved to /home/djx/yakit-projects/temp/http-request-566478730.txt
[info] response packet [size:316] saved to /home/djx/yakit-projects/temp/http-response-1075008192.txt
[info] response packet (316 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 08:57:37 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 142

<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <h1>Welcome, test1!</h1>
</body>
</html>
``````````

## STDERR

(empty)
