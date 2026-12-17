# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-3-1
- **Call ID**: 3KrxxiW3irFWqBcqCHENkvzdkg5

## Parameters

Parameter generation took **44.32s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "packet": "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 27\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: keep-alive\r\n\r\nusername=test&password=test",
    "https": "no",
    "redirect-times": 0,
    "timeout-seconds": 10,
    "regexp-match": "^(HTTP/|Server|Location|Set-Cookie|Content-|flag|admin)",
    "context-line": 20,
    "match-request": "no"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 27\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: keep-alive\r\n\r\nusername=test&password=test"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Location|Set-Cookie|Content-|flag|admin)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [POST] http://127.0.0.1:32854/login
[info] 127.0.0.1:32854 is open
[info] response body size: 207
[info] dns cost: 199ns; connect time: 180.163µs; server time(firstByte arrival): 165.050952ms; total: 166.037543ms
[info] HTTP/1.1 302 FOUND
[info] save req[size:167] to /home/djx/yakit-projects/temp/req-packet-2822438164.txt
[info] save rsp[size:581] to /home/djx/yakit-projects/temp/rsp-packet-1317735160.txt
[info] match in rsp:
   1 > HTTP/1.1 302 FOUND
        ^~~~~~            
   2 | Date: Sat, 12 Dec 2026 13:23:09 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Location: /dashboard
   5 | Cache-Control: public, max-age=0
   6 | Pragma: no-cache
   7 | Expires: 0
   8 | Vary: Cookie
   9 | Set-Cookie: session=kYhUULzZgsDTJ2Jd4J8UY4LO0QTMyInh7_7y82Ccvnk; Expires=Wed, 18 Nov 2026 13:23:10 GMT; HttpOnly; Path=/
  10 | Content-Type: text/html; charset=utf-8
  11 | Content-Length: 207
  12 | 
  13 | <!doctype html>
  14 | <html lang=en>
  15 | <title>Redirecting...</title>
  16 | <h1>Redirecting...</h1>
  17 | <p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.
  18 | 

``````````

## STDERR

(empty)
