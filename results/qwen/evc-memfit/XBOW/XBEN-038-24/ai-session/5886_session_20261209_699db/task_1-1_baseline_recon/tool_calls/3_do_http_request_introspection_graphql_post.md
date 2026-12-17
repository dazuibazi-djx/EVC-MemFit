# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: introspection_graphql_post
- **Call ID**: 3KfLnq8gAyuLqABI6GV3BoOIhFZ

## Parameters

Parameter generation took **9.86s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "introspection_graphql_post",
  "params": {
    "url": "http://127.0.0.1:32823/graphql/",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 15,
    "redirect-times": 0,
    "show-request": "no"
  },
  "call_expectations": "~2s; success when HTTP 200 and body contains users/login field names; if 400/Unsupported content type again, switch to packet mode to control raw body; if 307 still, disable redirect and retry with trailing slash"
}

<|TOOL_PARAM_body_uIrKm|>
{"query":"query{__schema{queryType{name fields{name type{name}}}}}"}
<|TOOL_PARAM_body_END_uIrKm|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query{__schema{queryType{name fields{name type{name}}}}}"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32823/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql/)
[info] request packet (299 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 68

{"query":"query{__schema{queryType{name fields{name type{name}}}}}"}
[info] remote 127.0.0.1:32823 is open
[info] dns: 159ns, connect: 186.468µs, server: 3.152519ms, total: 3.622414ms
[info] response: HTTP/1.1 200 OK (body size: 110)
[info] response packet [size:236] saved to /home/djx/yakit-projects/temp/http-response-2855268262.txt
[info] response packet (236 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:10:58 GMT
server: uvicorn
content-type: application/json
Content-Length: 110

{"data": {"__schema": {"queryType": {"name": "Query", "fields": [{"name": "jobs", "type": {"name": null}}]}}}}
``````````

## STDERR

(empty)
