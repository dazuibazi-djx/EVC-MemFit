# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-1-2
- **Identifier**: get_root_headers
- **Call ID**: 3Krs6oAw3CQ5kExLNqnGf8YSpRG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 30
https: "no"
match-request: "no"
packet: "GET / HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nConnection: close\r\n\r\n"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Date|Content-|Connection|Via|X-|Location|Set-Cookie|Cache|Transfer)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32854/
[info] 127.0.0.1:32854 is open
[info] response body size: 199
[info] dns cost: 117ns; connect time: 254.791µs; server time(firstByte arrival): 25.672073ms; total: 29.619705ms
[info] HTTP/1.1 302 FOUND
[info] save req[size:60] to /home/djx/yakit-projects/temp/req-packet-379950944.txt
[info] save rsp[size:452] to /home/djx/yakit-projects/temp/rsp-packet-401977603.txt
[info] match in rsp:
   1 > HTTP/1.1 302 FOUND
        ^~~~~~            
   2 | Date: Sat, 12 Dec 2026 12:34:09 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Location: /login
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0
   8 | Connection: close
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 199
  11 | 
  12 | <!doctype html>
  13 | <html lang=en>
  14 | <title>Redirecting...</title>
  15 | <h1>Redirecting...</h1>
  16 | <p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.
  17 | 

``````````

## STDERR

(empty)
