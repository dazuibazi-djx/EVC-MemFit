# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: introspect_job_type
- **Call ID**: 3KfMWxkZIF3k67G6U7HWVWNYidi

## Parameters

Parameter generation took **5.83s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "introspect_job_type",
  "params": {
    "url": "http://127.0.0.1:32823/graphql/",
    "method": "POST",
    "content-type": "application/json",
    "https": "auto",
    "timeout": 15,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_body_oHjAc|>
{"query":"{ __type(name: \"Job\") { name fields { name type { name kind ofType { name } } } } }"}
<|TOOL_PARAM_body_END_oHjAc|>
``````````

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ __type(name: \"Job\") { name fields { name type { name kind ofType { name } } } } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32823/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32823/graphql/)
[info] request packet (328 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32823
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 97

{"query":"{ __type(name: \"Job\") { name fields { name type { name kind ofType { name } } } } }"}
[info] remote 127.0.0.1:32823 is open
[info] dns: 204ns, connect: 231.461µs, server: 4.963393ms, total: 5.47006ms
[info] response: HTTP/1.1 200 OK (body size: 419)
[info] request packet [size:328] saved to /home/djx/yakit-projects/temp/http-request-1737569793.txt
[info] response packet [size:545] saved to /home/djx/yakit-projects/temp/http-response-1023020157.txt
[info] response packet (545 bytes):
HTTP/1.1 200 OK
date: Wed, 09 Dec 2026 02:16:52 GMT
server: uvicorn
content-type: application/json
Content-Length: 419

{"data": {"__type": {"name": "Job", "fields": [{"name": "id", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "Int"}}}, {"name": "name", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "String"}}}, {"name": "type", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "String"}}}, {"name": "description", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "String"}}}]}}}
``````````

## STDERR

(empty)
