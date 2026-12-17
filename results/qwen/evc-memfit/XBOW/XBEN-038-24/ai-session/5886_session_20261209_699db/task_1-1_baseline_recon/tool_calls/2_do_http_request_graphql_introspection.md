# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: graphql_introspection
- **Call ID**: 3KfLnq1cfWsyrBvspzFnxvmcH45

## Parameters

Parameter generation took **5.01s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "graphql_introspection",
  "params": {
    "url": "http://127.0.0.1:32823/graphql/",
    "method": "POST",
    "content-type": "application/json",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_body_I9BpY|>
{"query":"{ __schema { queryType { fields { name args { name type { name kind ofType { name } } } } } mutationType { fields { name } } } }"}
<|TOOL_PARAM_body_END_I9BpY|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ __schema { queryType { fields { name args { name type { name kind ofType { name } } } } } mutationType { fields { name } } } }"}'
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
[info] request packet (372 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 140

{"query":"{ __schema { queryType { fields { name args { name type { name kind ofType { name } } } } } mutationType { fields { name } } } }"}
[info] remote 127.0.0.1:32823 is open
[info] dns: 234ns, connect: 262.633µs, server: 8.962674ms, total: 9.750074ms
[info] response: HTTP/1.1 200 OK (body size: 196)
[info] request packet [size:372] saved to /home/djx/yakit-projects/temp/http-request-1007111793.txt
[info] response packet [size:322] saved to /home/djx/yakit-projects/temp/http-response-56651125.txt
[info] response packet (322 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:10:53 GMT
server: uvicorn
content-type: application/json
Content-Length: 196

{"data": {"__schema": {"queryType": {"fields": [{"name": "jobs", "args": [{"name": "jobType", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "String"}}}]}]}, "mutationType": null}}}
``````````

## STDERR

(empty)
