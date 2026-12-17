# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Call ID**: 3KvNpOTe5t03TcdVMG3Wh83t1tL

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
packet: |-
    POST /api/users HTTP/1.1
    Host: 127.0.0.1:5003
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Content-Type: application/json
    Connection: close

    {"query":"query { users(search: \"{\\\"flag\\\": {\\\"$eq\\\": false}}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}
redirect-times: 3
show-request: "no"
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: Packet (raw HTTP request)
[info] packet target: [POST] http://127.0.0.1:5003/api/users (https=false)
[info] request packet (398 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Connection: close
Content-Length: 147

{"query":"query { users(search: \"{\\\"flag\\\": {\\\"$eq\\\": false}}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 227ns, connect: 399.938µs, server: 4.710381ms, total: 16.120835ms
[info] response: HTTP/1.1 200 OK (body size: 18)
[info] response packet [size:183] saved to /home/djx/yakit-projects/temp/http-response-4054874479.txt
[info] response packet (183 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 18:24:24 GMT
Content-Type: application/json
Connection: close
Content-Length: 18

{
  "users": []
}

``````````

## STDERR

(empty)
