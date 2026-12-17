# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: probe_graphql_domains_root
- **Call ID**: 3KvMevEYfxvWLHu4h3NJ92avaI4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { domains { username email } }"}'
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
[info] request packet (279 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 48

{"query":"query { domains { username email } }"}
[info] remote 127.0.0.1:5003 is open
[info] dns: 346ns, connect: 254.462µs, server: 2.465058ms, total: 13.227757ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 78)
[info] response packet [size:252] saved to /home/djx/yakit-projects/temp/http-response-1305129295.txt
[info] response packet (252 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 18:14:46 GMT
Content-Type: application/json
Connection: close
Content-Length: 78

{
  "errors": [
    "Cannot query field \"domains\" on type \"Query\"."
  ]
}

``````````

## STDERR

(empty)
