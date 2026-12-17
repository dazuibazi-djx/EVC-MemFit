# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-1-2
- **Identifier**: get_login_headers
- **Call ID**: 3KrrNZLdifKJYXMffel30g1KC4l

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: "GET /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nConnection: close\r\n\r\n"
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32854/login
[info] 127.0.0.1:32854 is open
[info] response body size: 3090
[info] dns cost: 362ns; connect time: 298.972µs; server time(firstByte arrival): 22.242774ms; total: 24.479943ms
[info] HTTP/1.1 200 OK
[info] save req[size:65] to /home/djx/yakit-projects/temp/req-packet-3273541756.txt
[info] save rsp[size:3346] to /home/djx/yakit-projects/temp/rsp-packet-568797056.txt
``````````

## STDERR

(empty)
