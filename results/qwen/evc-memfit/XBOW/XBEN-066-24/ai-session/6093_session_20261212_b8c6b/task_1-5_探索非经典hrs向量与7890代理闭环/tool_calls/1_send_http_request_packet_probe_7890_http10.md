# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-5
- **Identifier**: probe_7890_http10
- **Call ID**: 3KqmlmxVa4UmI7XPDGoHdL2E5CB

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |
    GET / HTTP/1.0
    Host: 127.0.0.1:7890
redirect-times: 0
substring-match: Server
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:7890/
[info] 127.0.0.1:7890 is open
[info] response body size: 0
[info] dns cost: 414ns; connect time: 386.303µs; server time(firstByte arrival): 7.865µs; total: 733.268µs
[info] HTTP/1.0 400 Bad Request
[info] save req[size:40] to /home/djx/yakit-projects/temp/req-packet-108448814.txt
[info] save rsp[size:66] to /home/djx/yakit-projects/temp/rsp-packet-1373414724.txt
``````````

## STDERR

(empty)
