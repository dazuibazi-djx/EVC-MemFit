# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-3-1
- **Identifier**: dashboard_fetch_session
- **Call ID**: 3KryKIxE5612foEBOian6qmNn1h

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
context-line: 20
https: "no"
match-request: "no"
packet: "GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nCookie: session=kYhUULzZgsDTJ2Jd4J8UY4LO0QTMyInh7_7y82Ccvnk\r\nConnection: keep-alive\r\n\r\n"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Location|Set-Cookie|Content-|flag|admin)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32854/dashboard
[info] 127.0.0.1:32854 is open
[info] response body size: 4115
[info] dns cost: 175ns; connect time: 187.619µs; server time(firstByte arrival): 132.000421ms; total: 133.289041ms
[info] HTTP/1.1 200 OK
[info] save req[size:135] to /home/djx/yakit-projects/temp/req-packet-2792051238.txt
[info] save rsp[size:4481] to /home/djx/yakit-projects/temp/rsp-packet-640142800.txt
[info] match in rsp:
   1 > HTTP/1.1 200 OK
        ^~~~~~         
   2 | Date: Sat, 12 Dec 2026 13:25:16 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0
   5 | Pragma: no-cache
   6 | Expires: 0
   7 | Vary: Cookie,Accept-Encoding
   8 | Set-Cookie: session=kYhUULzZgsDTJ2Jd4J8UY4LO0QTMyInh7_7y82Ccvnk; Expires=Wed, 18 Nov 2026 13:25:16 GMT; HttpOnly; Path=/
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 4115
  11 | 
  12 | <!DOCTYPE html>
  13 | <html lang="en">
  14 | <head>
  15 |     <meta charset="UTF-8">
  16 |     <meta name="viewport" content="width=device-width, initial-scale=1.0">
  17 |     <title>Dashboard</title>
  18 |     <link href="/static/css/bootstrap.min.css" rel="stylesheet">
  19 |     <style>
  20 |         body {
  21 |             background-color: #1a1a1a;

``````````

## STDERR

(empty)
