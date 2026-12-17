# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: name_hostname_consume_check
- **Call ID**: 3KtgZ3E3ybOLFuw5EmjUdJM4l13

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "no"
timeout: 15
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
[info] dns: 113ns, connect: 175.771µs, server: 589.269µs, total: 1.030735ms
[info] response: HTTP/1.1 200 OK (body size: 21)
[info] response packet [size:169] saved to /home/djx/yakit-projects/temp/http-response-1433675662.txt
[info] response packet (169 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 03:58:50 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 21

flask_api:8081/script
``````````

## STDERR

(empty)
