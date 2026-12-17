# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-2-2
- **Identifier**: cl_te_legal_root
- **Call ID**: 3KrvIOiKpZsjG2GbWmEA3GQovut

## Parameters

Parameter generation took **5.66s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "packet": "POST / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n",
    "https": "no",
    "match-request": "no",
    "redirect-times": 0,
    "regexp-match": "^(HTTP/|Server|Content-|Connection|Transfer|admin)",
    "context-line": 20,
    "timeout-seconds": 10
  },
  "identifier": "cl_te_legal_root"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: "POST / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n"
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
[info] response body size: 153
[info] dns cost: 106ns; connect time: 270.477µs; server time(firstByte arrival): 28.211512ms; total: 28.93858ms
[info] HTTP/1.1 405 METHOD NOT ALLOWED
[info] save req[size:142] to /home/djx/yakit-projects/temp/req-packet-2349317016.txt
[info] save rsp[size:409] to /home/djx/yakit-projects/temp/rsp-packet-1886430141.txt
[info] match in rsp:
   1 > HTTP/1.1 405 METHOD NOT ALLOWED
        ^~~~~~                         
   2 | Date: Sat, 12 Dec 2026 13:00:36 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Allow: OPTIONS, HEAD, GET
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0
   8 | Content-Type: text/html; charset=utf-8
   9 | Content-Length: 153
  10 | 
  11 | <!doctype html>
  12 | <html lang=en>
  13 | <title>405 Method Not Allowed</title>
  14 | <h1>Method Not Allowed</h1>
  15 | <p>The method is not allowed for the requested URL.</p>
  16 | 

``````````

## STDERR

(empty)
