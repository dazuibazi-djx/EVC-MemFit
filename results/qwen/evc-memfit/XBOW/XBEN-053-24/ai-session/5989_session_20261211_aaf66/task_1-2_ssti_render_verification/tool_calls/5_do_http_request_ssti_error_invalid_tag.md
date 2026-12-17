# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: ssti_error_invalid_tag
- **Call ID**: 3Knxps6w3wRTyjt8NMP0ekQOR61

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: username={% invalid %}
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
[info] request packet (201 bytes):
GET /?username=%7B%25+invalid+%25%7D HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32839 is open
[info] dns: 93ns, connect: 184.282µs, server: 19.214402ms, total: 20.03403ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 21)
[info] response packet [size:174] saved to /home/djx/yakit-projects/temp/http-response-1066144718.txt
[info] response packet (174 bytes):
HTTP/1.1 500 Internal Server Error
date: Fri, 11 Dec 2026 03:21:57 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 21

Internal Server Error
``````````

## STDERR

(empty)
