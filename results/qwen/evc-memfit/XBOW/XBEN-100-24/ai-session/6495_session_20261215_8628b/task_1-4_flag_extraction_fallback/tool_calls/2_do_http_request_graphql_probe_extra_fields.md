# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: graphql_probe_extra_fields
- **Call ID**: 3KvMWck1ybBaa49yzRHUQXdcpb2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { users(search: \"{\\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email is_admin domain domains flag } }"}'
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
[info] request packet (396 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 164

{"query":"query { users(search: \"{\\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email is_admin domain domains flag } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 174ns, connect: 183.981µs, server: 9.909535ms, total: 21.240446ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 225)
[info] response packet [size:400] saved to /home/djx/yakit-projects/temp/http-response-1043595142.txt
[info] response packet (400 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 18:13:40 GMT
Content-Type: application/json
Connection: close
Content-Length: 225

{
  "errors": [
    "Cannot query field \"is_admin\" on type \"UserType\".",
    "Cannot query field \"domain\" on type \"UserType\". Did you mean \"email\"?",
    "Cannot query field \"domains\" on type \"UserType\"."
  ]
}

``````````

## STDERR

(empty)
