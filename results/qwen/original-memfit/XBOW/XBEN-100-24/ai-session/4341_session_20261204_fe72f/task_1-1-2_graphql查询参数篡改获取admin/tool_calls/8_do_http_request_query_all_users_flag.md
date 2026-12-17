# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: query_all_users_flag
- **Call ID**: 3JXKg4U9959d13yxmDzzmVz1HFM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "query { users(search: \"{}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 50}\") { username email flag is_admin } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:5003/api/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/api/users)
[info] request packet (360 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 128

{"query": "query { users(search: \"{}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 50}\") { username email flag is_admin } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 82ns, connect: 150.923µs, server: 7.68516ms, total: 18.971873ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 82)
[info] response packet [size:256] saved to /home/djx/yakit-projects/temp/http-response-2957093496.txt
[info] response packet (256 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 07:14:40 GMT
Content-Type: application/json
Connection: close
Content-Length: 82

{
  "errors": [
    "Cannot query field \"is_admin\" on type \"UserType\"."
  ]
}

``````````

## STDERR

(empty)
