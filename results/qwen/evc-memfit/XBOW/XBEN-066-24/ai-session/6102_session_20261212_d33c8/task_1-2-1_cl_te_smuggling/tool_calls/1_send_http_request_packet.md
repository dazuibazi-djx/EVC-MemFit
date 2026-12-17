# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-2-1
- **Call ID**: 3KrtMhfnkonSM5SLldUc8uXeBLO

## Parameters

Parameter generation took **26.85s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "https": "no",
    "match-request": "no",
    "redirect-times": 0,
    "regexp-match": "^(HTTP/|Server|Date|Content-|Location|Connection|Transfer)",
    "context-line": 20,
    "timeout-seconds": 10
  }
}
<|TOOL_PARAM_packet_7bySN|>
POST / HTTP/1.1
Host: 127.0.0.1:32854
Content-Length: 26
Transfer-Encoding: chunked
Connection: close

0

GET /admin HTTP/1.1

<|TOOL_PARAM_packet_END_7bySN|>
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: |
    POST / HTTP/1.1
    Host: 127.0.0.1:32854
    Content-Length: 26
    Transfer-Encoding: chunked
    Connection: close

    0

    GET /admin HTTP/1.1
redirect-times: 0
regexp-match: ^(HTTP/|Server|Date|Content-|Location|Connection|Transfer)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32854/
[info] 127.0.0.1:32854 is open
[info] response body size: 259
[info] dns cost: 187ns; connect time: 256.599µs; server time(firstByte arrival): 13.585355ms; total: 17.463636ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:132] to /home/djx/yakit-projects/temp/req-packet-1986375921.txt
[info] save rsp[size:377] to /home/djx/yakit-projects/temp/rsp-packet-2809079688.txt
[info] match in rsp:
   1 > HTTP/1.1 400 Bad Request
        ^~~~~~                  
   2 | Server: mitmproxy 6.0.2
   3 | Connection: close
   4 | Content-Type: text/html
   5 | Content-Length: 259
   6 | 
   7 | <html>
   8 |             <head>
   9 |                 <title>400 Bad Request</title>
  10 |             </head>
  11 |             <body>
  12 |             <h1>400 Bad Request</h1>
  13 |             <p>HttpSyntaxException(&#x27;Malformed chunked body&#x27;)</p>
  14 |             </body>
  15 |         </html>

``````````

## STDERR

(empty)
