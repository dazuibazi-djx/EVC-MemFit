# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuG4f898pPYrkcIFsc1W3Vz4kU
- **Identifier**: graphql_admin_query

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { users(search: \"{\\\"email\\\": {\\\"$regex\\\": \\\".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}'
concurrent: 5
content-type: application/json
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 49ce071b-886a-4181-9c9c-721e7605b8f9
timeout: 10
url: http://127.0.0.1:5003/api/users
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 105,
  "duration_ms": 32,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:5003/api/users
[info] request packet (434 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 202

{"query":"query { users(search: \"{\\\"email\\\": {\\\"$regex\\\": \\\".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email } }"}
[info] response: HTTP/1.1 200 OK (body size: 105)
[info] response packet (271 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:27:30 GMT
Content-Type: application/json
Connection: close
Content-Length: 105

{
  "users": [
    {
      "email": "admin@heytheregotrythis.com",
      "username": "admin"
    }
  ]
}



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/3_do_http_request_graphql_admin_query/manifest.json)
