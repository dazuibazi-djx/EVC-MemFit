# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ETdTFecGf3sAtERaA8tUb71P8H

## Parameters

Parameter generation took **0.64s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32836/",
    "method": "GET",
    "show-request": "yes",
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32836/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32836/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32836
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32836 is open
[info] dns: 152ns, connect: 150.806µs, server: 1.041453ms, total: 1.537408ms
[info] response: HTTP/1.1 200 OK (body size: 45)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-3636573044.txt
[info] response packet [size:270] saved to /home/djx/yakit-projects/temp/http-response-943040599.txt
[info] response packet (270 bytes):
HTTP/1.1 200 OK
Date: Sun, 31 May 2026 05:48:22 GMT
Server: Apache/2.4.49 (Unix)
Last-Modified: Mon, 11 Jun 2007 18:53:14 GMT
ETag: "2d-432a5e4a73a80"
Accept-Ranges: bytes
Content-Type: text/html
Content-Length: 45

<html><body><h1>It works!</h1></body></html>

``````````

## STDERR

(empty)
