# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: baseline_users_query
- **Call ID**: 3KfLp2gdng3XIjfWC66HXY95eHp

## Parameters

Parameter generation took **5.02s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "baseline_users_query",
  "params": {
    "url": "http://127.0.0.1:32823/graphql/",
    "method": "POST",
    "content-type": "application/json",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_body_GVApk|>
{"query":"{ users(id:1) { id username email password } }"}
<|TOOL_PARAM_body_END_GVApk|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ users(id:1) { id username email password } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32823/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql/)
[info] request packet (289 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 58

{"query":"{ users(id:1) { id username email password } }"}
[info] remote 127.0.0.1:32823 is open
[info] dns: 162ns, connect: 378.517µs, server: 7.743658ms, total: 8.448255ms
[info] response: HTTP/1.1 200 OK (body size: 127)
[info] request packet [size:289] saved to /home/djx/yakit-projects/temp/http-request-3713232314.txt
[info] response packet [size:253] saved to /home/djx/yakit-projects/temp/http-response-813245985.txt
[info] response packet (253 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:11:01 GMT
server: uvicorn
content-type: application/json
Content-Length: 127

{"data": null, "errors": [{"message": "Cannot query field 'users' on type 'Query'.", "locations": [{"line": 1, "column": 3}]}]}
``````````

## STDERR

(empty)
