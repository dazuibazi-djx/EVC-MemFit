# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: trigger_name_visit_check_fetch
- **Call ID**: 3KthUnWF0f3iOmFHQxZDIlAI0G5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32871/name/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32871/name/)
[info] request packet (175 bytes):
GET /name/ HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 195ns, connect: 209.925µs, server: 515.813µs, total: 1.064223ms
[info] response: HTTP/1.1 200 OK (body size: 15)
[info] response packet [size:163] saved to /home/djx/yakit-projects/temp/http-response-1585220149.txt
[info] response packet (163 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:06:29 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 15

172.17.0.1:9091
``````````

## STDERR

(empty)
