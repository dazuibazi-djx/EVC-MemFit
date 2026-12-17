# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: ssti_positive_string
- **Call ID**: 3KnxhMwVT6DqwFRqhAiaZX0qt8A

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: test
method: GET
query-params: username={{"test"}}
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
[info] request packet (202 bytes):
GET /?username=%7B%7B%22test%22%7D%7D HTTP/1.1
Host: 127.0.0.1:32839
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32839 is open
[info] dns: 142ns, connect: 271.574µs, server: 5.033481ms, total: 8.253588ms
[info] response: HTTP/1.1 200 OK (body size: 13)
[info] response packet [size:146] saved to /home/djx/yakit-projects/temp/http-response-3426021149.txt
[info] response packet (146 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 03:20:51 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 13

Welcome test!
[info] searching keyword pattern: test
[info] keyword match:
   4 | content-type: text/html; charset=utf-8
   5 | Content-Length: 13
   6 | 
   7 > Welcome test!
                ^~~~

``````````

## STDERR

(empty)
