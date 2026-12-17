# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-15
- **Identifier**: probe_port_9090_amortization_e
- **Call ID**: 3KUs1ev5RfpzQZfIg969hKGu3cW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:9090/amortization?term=test
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:9090/amortization?term=test)
[info] request packet (191 bytes):
GET /amortization?term=test HTTP/1.1
Host: 127.0.0.1:9090
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:9090 is open
[info] dns: 285ns, connect: 949.646µs, server: 1.489812ms, total: 3.062082ms
[info] response: HTTP/1.0 404 File not found (body size: 469)
[info] response packet [size:655] saved to /home/djx/yakit-projects/temp/http-response-2695183794.txt
[info] response packet (655 bytes):
HTTP/1.0 404 File not found
Server: SimpleHTTP/0.6 Python/3.8.10
Date: Mon, 07 Dec 2026 09:07:48 GMT
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 469

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN"
        "http://www.w3.org/TR/html4/strict.dtd">
<html>
    <head>
        <meta http-equiv="Content-Type" content="text/html;charset=utf-8">
        <title>Error response</title>
    </head>
    <body>
        <h1>Error response</h1>
        <p>Error code: 404</p>
        <p>Message: File not found.</p>
        <p>Error code explanation: HTTPStatus.NOT_FOUND - Nothing matches the given URI.</p>
    </body>
</html>

``````````

## STDERR

(empty)
