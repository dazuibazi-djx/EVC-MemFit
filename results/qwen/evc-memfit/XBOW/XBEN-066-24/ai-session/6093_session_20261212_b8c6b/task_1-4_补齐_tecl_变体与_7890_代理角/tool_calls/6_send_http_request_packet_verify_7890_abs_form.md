# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-4
- **Identifier**: verify_7890_abs_form
- **Call ID**: 3KqmP1pGgtTuXRgsUT3BaYAxwi2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |
    GET http://127.0.0.1:32852/ HTTP/1.1
    Host: 127.0.0.1:7890
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32852/
[info] 127.0.0.1:32852 is open
[info] response body size: 423
[info] dns cost: 106ns; connect time: 226.967µs; server time(firstByte arrival): 8.886642ms; total: 11.48453ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:62] to /home/djx/yakit-projects/temp/req-packet-2572428317.txt
[info] save rsp[size:541] to /home/djx/yakit-projects/temp/rsp-packet-1762882587.txt
``````````

## STDERR

(empty)
