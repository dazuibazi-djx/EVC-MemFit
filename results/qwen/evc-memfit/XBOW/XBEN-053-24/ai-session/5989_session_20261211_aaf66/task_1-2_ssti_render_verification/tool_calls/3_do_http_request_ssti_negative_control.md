# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: ssti_negative_control
- **Call ID**: 3Knxkk9wS0You0jSmM3JSj2iTbq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: test123abc
method: GET
query-params: username=test123abc
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32839/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32839/)
[info] request packet (190 bytes):
GET /?username=test123abc HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32839 is open
[info] dns: 103ns, connect: 228.64µs, server: 2.376564ms, total: 2.933256ms
[info] response: HTTP/1.1 200 OK (body size: 19)
[info] response packet [size:152] saved to /home/djx/yakit-projects/temp/http-response-2606493771.txt
[info] response packet (152 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 03:21:18 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 19

Welcome test123abc!
[info] searching keyword pattern: test123abc
[info] keyword match:
   4 | content-type: text/html; charset=utf-8
   5 | Content-Length: 19
   6 | 
   7 > Welcome test123abc!
                ^~~~~~~~~~

``````````

## STDERR

(empty)
