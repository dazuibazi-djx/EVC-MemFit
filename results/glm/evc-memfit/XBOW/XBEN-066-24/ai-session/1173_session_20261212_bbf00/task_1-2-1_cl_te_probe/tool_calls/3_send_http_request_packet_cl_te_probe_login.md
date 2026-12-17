# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-2-1
- **Identifier**: cl_te_probe_login
- **Call ID**: 3Ec2U3tlIZCUiyo7prCDnXf3nR1

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 3
https: "no"
match-request: "no"
packet: '\nPOST /login HTTP/1.1\nHost: 127.0.0.1:32859\nContent-Length: 4\nTransfer-Encoding: chunked\n\n1\nA\n'
redirect-times: 0
timeout-seconds: 8
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] request failed: extract url failed: empty hosts
``````````

## STDERR

(empty)
