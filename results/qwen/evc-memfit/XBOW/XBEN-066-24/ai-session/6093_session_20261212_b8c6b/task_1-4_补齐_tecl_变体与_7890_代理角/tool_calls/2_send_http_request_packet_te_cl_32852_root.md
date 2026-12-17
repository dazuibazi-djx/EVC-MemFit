# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-4
- **Identifier**: te_cl_32852_root
- **Call ID**: 3Kqm47zdemDObsaoMT6nLVSc4Gy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |-
    POST / HTTP/1.1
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
[info] HTTP REQ [POST] http://127.0.0.1:32852/
[info] 127.0.0.1:32852 is open
[info] response body size: 259
[info] dns cost: 82ns; connect time: 322.599µs; server time(firstByte arrival): 13.679068ms; total: 16.820119ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:101] to /home/djx/yakit-projects/temp/req-packet-3247933537.txt
[info] save rsp[size:377] to /home/djx/yakit-projects/temp/rsp-packet-2461340977.txt
``````````

## STDERR

(empty)
