# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: set_name_to_payload_host
- **Call ID**: 3KthRN6UFf84xB8JAYemGqDWj4s

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=172.17.0.1:9091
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
GET /name/set?name=172.17.0.1%3A9091 HTTP/1.1
Host: 127.0.0.1:32871
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32871 is open
[info] dns: 205ns, connect: 314.284µs, server: 977.27µs, total: 1.976688ms
[info] response: HTTP/1.1 200 OK (body size: 32)
[info] response packet [size:180] saved to /home/djx/yakit-projects/temp/http-response-537512187.txt
[info] response packet (180 bytes):
HTTP/1.1 200 OK
Server: nginx/1.31.1
Date: Mon, 14 Dec 2026 04:06:02 GMT
Content-Type: text/plain
Connection: keep-alive
Content-Length: 32

Hostname set to: 172.17.0.1:9091
``````````

## STDERR

(empty)
