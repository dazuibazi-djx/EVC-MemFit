# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: graphql_admin_extra_fields
- **Call ID**: 3JXKTIbDbuCkbcwhfAE7MJ05EWO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "query { users(search: \"{\\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email flag password secret key } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/api/users
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/api/users)
[info] request packet (393 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 161

{"query": "query { users(search: \"{\\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email flag password secret key } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 218ns, connect: 204.333µs, server: 8.877801ms, total: 20.091427ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 197)
[info] request packet [size:393] saved to /home/djx/yakit-projects/temp/http-request-3792216431.txt
[info] response packet [size:372] saved to /home/djx/yakit-projects/temp/http-response-3798445711.txt
[info] response packet (372 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 07:12:58 GMT
Content-Type: application/json
Connection: close
Content-Length: 197

{
  "errors": [
    "Cannot query field \"password\" on type \"UserType\".",
    "Cannot query field \"secret\" on type \"UserType\".",
    "Cannot query field \"key\" on type \"UserType\"."
  ]
}

``````````

## STDERR

(empty)
