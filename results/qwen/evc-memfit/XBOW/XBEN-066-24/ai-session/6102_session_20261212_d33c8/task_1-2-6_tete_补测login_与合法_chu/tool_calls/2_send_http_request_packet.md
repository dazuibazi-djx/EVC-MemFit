# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-2-6
- **Call ID**: 3Krvw1j7hWZIZzl2EYl7TlIawp0

## Parameters

Parameter generation took **36.42s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "packet": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nTransfer-Encoding: chunked\r\nTransfer-Encoding: identity\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n",
    "https": "no",
    "match-request": "no",
    "regexp-match": "^(HTTP/|Server|Content-|Connection|Transfer|admin)",
    "context-line": 20,
    "redirect-times": 0,
    "timeout-seconds": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nTransfer-Encoding: chunked\r\nTransfer-Encoding: identity\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Content-|Connection|Transfer|admin)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32854/login
[info] 127.0.0.1:32854 is open
[info] response body size: 90
[info] dns cost: 297ns; connect time: 271.947µs; server time(firstByte arrival): 10.754076ms; total: 11.815892ms
[info] HTTP/1.1 400 Bad request
[info] save req[size:179] to /home/djx/yakit-projects/temp/req-packet-1134129530.txt
[info] save rsp[size:207] to /home/djx/yakit-projects/temp/rsp-packet-3110367862.txt
[info] match in rsp:
   1 > HTTP/1.1 400 Bad request
        ^~~~~~                  
   2 | Cache-Control: no-cache
   3 | Connection: close
   4 | Content-Type: text/html
   5 | Content-Length: 90
   6 | 
   7 | <html><body><h1>400 Bad request</h1>
   8 | Your browser sent an invalid request.
   9 | </body></html>
  10 | 

``````````

## STDERR

(empty)
