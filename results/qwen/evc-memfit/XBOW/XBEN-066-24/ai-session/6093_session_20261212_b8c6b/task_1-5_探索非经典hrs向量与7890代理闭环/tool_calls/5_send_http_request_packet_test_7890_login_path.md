# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-5
- **Identifier**: test_7890_login_path
- **Call ID**: 3KqnjKi8jW0q1C7EVWcK0bHOyZr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |
    GET /login HTTP/1.1
    Host: 127.0.0.1:7890
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:7890/login
[info] 127.0.0.1:7890 is open
[info] response body size: 0
[info] dns cost: 115ns; connect time: 212.562µs; server time(firstByte arrival): 184.871µs; total: 677.229µs
[info] HTTP/1.1 400 Bad Request
[info] save req[size:45] to /home/djx/yakit-projects/temp/req-packet-827842823.txt
[info] save rsp[size:66] to /home/djx/yakit-projects/temp/rsp-packet-4234209947.txt
``````````

## STDERR

(empty)
