# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: check_500_response_body
- **Call ID**: 3IfGnQ3aHu5VHWAKQ6Vjn5SNO9t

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
url: http://127.0.0.1:32795/static/../
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32795/static/../)
[info] request packet (180 bytes):
GET /static/../ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32795 is open
[info] dns: 87ns, connect: 292.977µs, server: 3.084083ms, total: 3.959324ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 59)
[info] request packet [size:180] saved to /home/djx/yakit-projects/temp/http-request-3404998451.txt
[info] response packet [size:218] saved to /home/djx/yakit-projects/temp/http-response-2689923198.txt
[info] response packet (218 bytes):
HTTP/1.1 500 Internal Server Error
Date: Thu, 03 Dec 2026 03:52:55 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/plain
Content-Length: 59

A server error occurred.  Please contact the administrator.
``````````

## STDERR

(empty)
