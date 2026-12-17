# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: ssti_probe_name_set
- **Call ID**: 3KtgQXJvX7ub1cNzGRuTrwOns4s

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name={{7*7}}
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/name/set
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/name/set)
[info] request packet (201 bytes):
GET /name/set?name=%7B%7B7%2A7%7D%7D HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 102ns, connect: 203.646µs, server: 1.165219ms, total: 1.60853ms
[info] response: HTTP/1.1 200 OK (body size: 24)
[info] response packet [size:172] saved to /home/djx/yakit-projects/temp/http-response-705760283.txt
[info] response packet (172 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:57:43 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 24

Hostname set to: {{7*7}}
``````````

## STDERR

(empty)
