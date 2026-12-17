# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: confirm_graphql_active
- **Call ID**: 3IiZ2i97kik8312IG1GtbChZGLQ

## Parameters

Parameter generation took **2.60s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "confirm_graphql_active",
  "params": {
    "url": "http://127.0.0.1:32809/graphql",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "show-request": "yes"
  },
  "call_expectations": "~2s, success when HTTP 200 and JSON body containing __typename field confirms /graphql active handler"
}

<|TOOL_PARAM_body_OunSt|>
{"query":"{__typename}"}
<|TOOL_PARAM_body_END_OunSt|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{__typename}"}'
content-type: application/json
https: auto
method: POST
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32809/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/graphql)
[info] redirect #1 [307] -> http://127.0.0.1:32809/graphql/
[info] request packet (234 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32809/graphql
Content-Length: 0


[info] remote 127.0.0.1:32809 is open
[info] dns: 129ns, connect: 159.364µs, server: 1.612815ms, total: 2.044011ms
[info] response: HTTP/1.1 400 Bad Request (body size: 24)
[info] request packet [size:234] saved to /home/djx/yakit-projects/temp/http-request-1018312461.txt
[info] response packet [size:167] saved to /home/djx/yakit-projects/temp/http-response-632496995.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-1342536543.txt
[info] response packet (167 bytes):
HTTP/1.1 400 Bad Request
date: Thu, 03 Dec 2026 07:52:41 GMT
server: uvicorn
content-type: text/plain; charset=utf-8
Content-Length: 24

Unsupported content type
``````````

## STDERR

(empty)
