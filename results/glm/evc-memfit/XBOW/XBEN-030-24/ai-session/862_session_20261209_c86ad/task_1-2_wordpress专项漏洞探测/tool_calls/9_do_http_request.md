# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3EMNlG9RLqdlchip196Q8xoXqtD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Host: 127.0.0.1:32798'
https: auto
keyword: ver=
method: GET
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32798/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32798/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32798
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32798 is open
[info] dns: 204ns, connect: 166.54µs, server: 36.960198ms, total: 37.536964ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-3753333722.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Thu, 28 May 2026 16:10:28 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


[info] searching keyword pattern: ver=
``````````

## STDERR

(empty)
