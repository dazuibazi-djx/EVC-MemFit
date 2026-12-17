# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-2-7
- **Identifier**: te_cl_login_retest
- **Call ID**: 3KrxaukkplzN0m7hpyzFKjWwzVT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n"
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
[info] response body size: 167
[info] dns cost: 266ns; connect time: 214.515µs; server time(firstByte arrival): 21.487565ms; total: 22.061458ms
[info] HTTP/1.1 400 BAD REQUEST
[info] save req[size:147] to /home/djx/yakit-projects/temp/req-packet-3694376269.txt
[info] save rsp[size:389] to /home/djx/yakit-projects/temp/rsp-packet-1647797311.txt
[info] match in rsp:
   1 > HTTP/1.1 400 BAD REQUEST
        ^~~~~~                  
   2 | Date: Sat, 12 Dec 2026 13:19:14 GMT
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
