# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-5
- **Call ID**: 3ELGXvgy10TeVpuZZDqAUX35Ifz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: GET
query-params: term={{7*7}}
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32789/amortization
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32789/amortization)
[info] request packet (205 bytes):
GET /amortization?term=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32789
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32789 is open
[info] dns: 407ns, connect: 314.903µs, server: 3.292378ms, total: 14.622243ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 51)
[info] response packet [size:297] saved to /home/djx/yakit-projects/temp/http-response-556713352.txt
[info] response packet (297 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 28 May 2026 06:41:19 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 51

GET parameter `term` contains forbidden characters.
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
