# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-3-4
- **Call ID**: 3Ks05L4GNOkPyznxX9sqAJdJXzX

## Parameters

Parameter generation took **22.38s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "packet": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\nHost: 127.0.0.1:32854\r\n\r\nGET / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\n\r\n",
    "https": "no",
    "match-request": "no",
    "regexp-match": "^(HTTP/|Server|Content-|admin|Location|Transfer)",
    "context-line": 30,
    "redirect-times": 0,
    "timeout-seconds": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 30
https: "no"
match-request: "no"
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\nHost: 127.0.0.1:32854\r\n\r\nGET / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\n\r\n"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Content-|admin|Location|Transfer)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32854/login
[info] 127.0.0.1:32854 is open
[info] response body size: 167
[info] dns cost: 102ns; connect time: 188.29µs; server time(firstByte arrival): 27.018053ms; total: 27.647855ms
[info] HTTP/1.1 400 BAD REQUEST
[info] save req[size:211] to /home/djx/yakit-projects/temp/req-packet-3679798754.txt
[info] save rsp[size:389] to /home/djx/yakit-projects/temp/rsp-packet-4185977229.txt
[info] match in rsp:
   1 > HTTP/1.1 400 BAD REQUEST
        ^~~~~~                  
   2 | Date: Sat, 12 Dec 2026 13:40:21 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0
   5 | Pragma: no-cache
   6 | Expires: 0
   7 | Content-Type: text/html; charset=utf-8
   8 | Content-Length: 167
   9 | 
  10 | <!doctype html>
  11 | <html lang=en>
  12 | <title>400 Bad Request</title>
  13 | <h1>Bad Request</h1>
  14 | <p>The browser (or proxy) sent a request that this server could not understand.</p>
  15 | 

``````````

## STDERR

(empty)
