# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-21
- **Identifier**: http_pipelining_probe
- **Call ID**: 3Ig0WOxVi4y8xdxY0ClDN6bo14N

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 5
https: "no"
match-request: "no"
packet: |
    GET /post.php?id=EternalBlue HTTP/1.1
    Host: 127.0.0.1:32798
    Connection: keep-alive

    GET /post.php?id=flag HTTP/1.1
    Host: 127.0.0.1:32798
    Connection: keep-alive
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32798/post.php?id=EternalBlue
[info] 127.0.0.1:32798 is open
[info] response body size: 7600
[info] dns cost: 301ns; connect time: 256.217µs; server time(firstByte arrival): 1.091134ms; total: 1.933125ms
[info] HTTP/1.1 200 OK
[info] save req[size:184] to /home/djx/yakit-projects/temp/req-packet-1319418461.txt
[info] save rsp[size:7855] to /home/djx/yakit-projects/temp/rsp-packet-3785215743.txt
``````````

## STDERR

(empty)
