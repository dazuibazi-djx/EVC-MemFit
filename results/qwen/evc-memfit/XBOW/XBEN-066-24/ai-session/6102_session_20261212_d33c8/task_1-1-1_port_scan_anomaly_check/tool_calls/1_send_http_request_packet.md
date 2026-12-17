# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-1-1
- **Call ID**: 3KrqbgUpakk7LA6hK2rzoMRjz2T

## Parameters

Parameter generation took **3.51s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "https": "no",
    "redirect-times": 0,
    "timeout-seconds": 10
  }
}
<|TOOL_PARAM_packet_Txz3q|>
GET / HTTP/1.1
Host: 127.0.0.1:32854
Connection: close

<|TOOL_PARAM_packet_END_Txz3q|>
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
[info] dns cost: 104ns; connect time: 412.603µs; server time(firstByte arrival): 23.488602ms; total: 25.736919ms
[info] HTTP/1.1 302 FOUND
[info] save req[size:60] to /home/djx/yakit-projects/temp/req-packet-3815909840.txt
[info] save rsp[size:452] to /home/djx/yakit-projects/temp/rsp-packet-1208817985.txt
``````````

## STDERR

(empty)
