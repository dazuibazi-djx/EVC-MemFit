# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: baseline_users_query
- **Call ID**: 3KfLkG9v4ipUfRziZLvBCBlVxhQ

## Parameters

Parameter generation took **5.91s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "baseline_users_query",
  "params": {
    "url": "http://127.0.0.1:32823/graphql",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "show-request": "yes"
  }
}

<|TOOL_PARAM_body_7I6VG|>
{"query":"query{users(id:1){id username email password}}"}
<|TOOL_PARAM_body_END_7I6VG|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query{users(id:1){id username email password}}"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32823/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql)
[info] redirect #1 [307] -> http://127.0.0.1:32823/graphql/
[info] request packet (234 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32823/graphql
Content-Length: 0


[info] remote 127.0.0.1:32823 is open
[info] dns: 201ns, connect: 176.892µs, server: 2.605268ms, total: 3.002667ms
[info] response: HTTP/1.1 400 Bad Request (body size: 24)
[info] request packet [size:234] saved to /home/djx/yakit-projects/temp/http-request-2236097019.txt
[info] response packet [size:167] saved to /home/djx/yakit-projects/temp/http-response-3208976829.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2709593201.txt
[info] response packet (167 bytes):
HTTP/1.1 400 Bad Request
date: Wed, 09 Dec 2026 02:10:24 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 24

Unsupported content type
``````````

## STDERR

(empty)
