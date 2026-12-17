# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-2-5
- **Call ID**: 3KrwZAmehGgtXfM4lNxkSEqZrjT

## Parameters

Parameter generation took **19.60s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "https": "no",
    "match-request": "no",
    "packet": "POST / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 30\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n15\r\nGET /admin HTTP/1.1\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n",
    "redirect-times": 0,
    "regexp-match": "^(HTTP/|Server|Content-|Connection|Transfer|admin)",
    "context-line": 20,
    "timeout-seconds": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: "POST / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 30\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n15\r\nGET /admin HTTP/1.1\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Content-|Connection|Transfer|admin)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32854/
[info] 127.0.0.1:32854 is open
[info] response body size: 259
[info] dns cost: 138ns; connect time: 228.363µs; server time(firstByte arrival): 11.306017ms; total: 13.980183ms
[info] HTTP/1.1 400 Bad Request
[info] save req[size:167] to /home/djx/yakit-projects/temp/req-packet-4052387585.txt
[info] save rsp[size:377] to /home/djx/yakit-projects/temp/rsp-packet-3957199336.txt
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
