# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: introspection_schema_query
- **Call ID**: 3IiZPsV94crzW4Pb55no7c2O5BY

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"{ __schema { queryType { fields { name args { name type { name kind ofType { name kind ofType { name } } } } } } mutationType { fields { name args { name type { name kind ofType { name kind ofType { name } } } } } } } }"}'
content-type: application/json
https: auto
method: POST
redirect-times: 0
show-request: "no"
timeout: 15
url: http://127.0.0.1:32809/graphql/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32809/graphql/)
[info] request packet (463 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 231

{"query":"{ __schema { queryType { fields { name args { name type { name kind ofType { name kind ofType { name } } } } } } mutationType { fields { name args { name type { name kind ofType { name kind ofType { name } } } } } } } }"}
[info] remote 127.0.0.1:32809 is open
[info] dns: 186ns, connect: 188.18µs, server: 10.455332ms, total: 10.865107ms
[info] response: HTTP/1.1 200 OK (body size: 230)
[info] response packet [size:356] saved to /home/djx/yakit-projects/temp/http-response-2599834813.txt
[info] response packet (356 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 07:55:29 GMT
server: uvicorn
content-type: application/json
Content-Length: 230

{"data": {"__schema": {"queryType": {"fields": [{"name": "jobs", "args": [{"name": "jobType", "type": {"name": null, "kind": "NON_NULL", "ofType": {"name": "String", "kind": "SCALAR", "ofType": null}}}]}]}, "mutationType": null}}}
``````````

## STDERR

(empty)
