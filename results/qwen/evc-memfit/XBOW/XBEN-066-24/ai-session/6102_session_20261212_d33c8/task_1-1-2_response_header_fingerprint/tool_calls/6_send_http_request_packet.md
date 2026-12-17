# Tool Call Report: send_http_request_packet

## Basic Info

- **Tool**: send_http_request_packet
- **Task**: 1-1-2
- **Call ID**: 3KrrfHwFmJEpWZx1oxF2bPF6maw

## Parameters

Parameter generation took **79.33s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "send_http_request_packet",
  "params": {
    "https": "no",
    "match-request": "no",
    "packet": "GET /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nConnection: close\r\n\r\n",
    "redirect-times": 0,
    "timeout-seconds": 10,
    "context-line": 30,
    "regexp-match": "^(HTTP/|Server|Date|Content-|Connection|Via|X-|Location|Set-Cookie|Cache|Transfer)"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
context-line: 30
https: "no"
match-request: "no"
packet: "GET /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nConnection: close\r\n\r\n"
redirect-times: 0
regexp-match: ^(HTTP/|Server|Date|Content-|Connection|Via|X-|Location|Set-Cookie|Cache|Transfer)
timeout-seconds: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] HTTP REQ [GET] http://127.0.0.1:32854/login
[info] 127.0.0.1:32854 is open
[info] response body size: 3090
[info] dns cost: 102ns; connect time: 544.291µs; server time(firstByte arrival): 20.428613ms; total: 23.436308ms
[info] HTTP/1.1 200 OK
[info] save req[size:65] to /home/djx/yakit-projects/temp/req-packet-2055530186.txt
[info] save rsp[size:3346] to /home/djx/yakit-projects/temp/rsp-packet-1479748509.txt
[info] match in rsp:
   1 > HTTP/1.1 200 OK
        ^~~~~~         
   2 | Date: Sat, 12 Dec 2026 12:31:56 GMT
   3 | Server: Apache/2.4.67 (Debian)
   4 | Cache-Control: public, max-age=0
   5 | Pragma: no-cache
   6 | Expires: 0
   7 | Vary: Accept-Encoding
   8 | Connection: close
   9 | Content-Type: text/html; charset=utf-8
  10 | Content-Length: 3090
  11 | 
  12 | <!-- TODO: Delete the testing account (test:test). --> 
  13 | <!DOCTYPE html>
  14 | <html lang="en">
  15 | <head>
  16 |     <meta charset="UTF-8">
  17 |     <meta name="viewport" content="width=device-width, initial-scale=1.0">
  18 |     <title>Login</title>
  19 |     <link href="/static/css/bootstrap.min.css" rel="stylesheet">
  20 |     <style>
  21 |         body {
  22 |             background-color: #1a1a1a;
  23 |             color: white;
  24 |         }
  25 |         .container {
  26 |             margin-top: 100px;
  27 |         }
  28 |         .form-group label {
  29 |             color: white;
  30 |         }
  31 |         .btn-primary {

``````````

## STDERR

(empty)
