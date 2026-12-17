# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: probe_7890_abs_form
- **Call ID**: 3Kqjcvp72z5CyYjrgJmWjk39qB2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
packet: |
    GET http://127.0.0.1:32852/ HTTP/1.1
    Host: 127.0.0.1:32852
    User-Agent: Mozilla/5.0
redirect-times: 0
show-request: "yes"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [GET] http://127.0.0.1:32852/ (https=false)
[info] request packet (88 bytes):
GET http://127.0.0.1:32852/ HTTP/1.1
Host: 127.0.0.1:32852
User-Agent: Mozilla/5.0


[info] remote 127.0.0.1:32852 is open
[info] dns: 85ns, connect: 252.847µs, server: 6.217987ms, total: 8.260285ms
[info] response: HTTP/1.1 400 Bad Request (body size: 423)
[info] request packet [size:88] saved to /home/djx/yakit-projects/temp/http-request-3141619093.txt
[info] response packet [size:541] saved to /home/djx/yakit-projects/temp/http-response-1682013260.txt
[info] response packet (541 bytes):
HTTP/1.1 400 Bad Request
Server: mitmproxy 6.0.2
Connection: close
Content-Type: text/html
Content-Length: 423

<html>
            <head>
                <title>400 Bad Request</title>
            </head>
            <body>
            <h1>400 Bad Request</h1>
            <p>HttpException(&#x27;Mitmproxy received an absolute-form request even though it is not running\nin regular mode. This usually indicates a misconfiguration,\nplease see the mitmproxy mode documentation for details.&#x27;)</p>
            </body>
        </html>
``````````

## STDERR

(empty)
