# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-1-2
- **Call ID**: 3KrqzuAeurLifY5LqM5nFvIma1P

## Parameters

Parameter generation took **21.91s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "packet": "",
    "https": "no",
    "redirect-times": 0,
    "timeout-seconds": 10
  }
}
<|TOOL_PARAM_packet_2MPO5|>
GET / HTTP/1.1
Host: 127.0.0.1:32854
Connection: close

<|TOOL_PARAM_packet_END_2MPO5|>
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |
    GET / HTTP/1.1
    Host: 127.0.0.1:32854
    Connection: close
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32854/
[info] 127.0.0.1:32854 is open
[info] response body size: 199
[info] dns cost: 101ns; connect time: 263.035µs; server time(firstByte arrival): 33.694585ms; total: 36.349439ms
[info] HTTP/1.1 302 FOUND
[info] save req[size:60] to /home/djx/yakit-projects/temp/req-packet-2977205144.txt
[info] save rsp[size:452] to /home/djx/yakit-projects/temp/rsp-packet-162614498.txt
``````````

## STDERR

(empty)
