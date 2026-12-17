# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Call ID**: 3EMKKKcc7fGEenAdbN421rJRSeg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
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
[info] dns: 241ns, connect: 184.385µs, server: 39.505373ms, total: 40.204795ms
[info] response: HTTP/1.1 301 Moved Permanently (body size: 0)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-2857788615.txt
[info] response packet [size:243] saved to /home/djx/yakit-projects/temp/http-response-1759050825.txt
[info] response packet (243 bytes):
HTTP/1.1 301 Moved Permanently
Date: Thu, 28 May 2026 15:42:12 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Redirect-By: WordPress
Location: http://127.0.0.1/
Content-Type: text/html; charset=UTF-8
Content-Length: 0


``````````

## STDERR

(empty)
