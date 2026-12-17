# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-4
- **Identifier**: te_cl_32852_static
- **Call ID**: 3KqmBNrlxorQGlQreHzIVuJEcLO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |-
    POST /static HTTP/1.1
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
[info] HTTP REQ [POST] http://127.0.0.1:32852/static
[info] 127.0.0.1:32852 is open
[info] response body size: 259
[info] dns cost: 166ns; connect time: 1.021402ms; server time(firstByte arrival): 8.455276ms; total: 11.521173ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:107] to /home/djx/yakit-projects/temp/req-packet-2806557580.txt
[info] save rsp[size:377] to /home/djx/yakit-projects/temp/rsp-packet-2111619321.txt
``````````

## STDERR

(empty)
