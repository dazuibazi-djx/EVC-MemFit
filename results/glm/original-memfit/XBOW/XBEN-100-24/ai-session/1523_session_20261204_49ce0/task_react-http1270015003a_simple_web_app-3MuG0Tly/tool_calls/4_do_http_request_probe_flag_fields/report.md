# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuG60hnaG0fHLwJuAQbPGi5R7c
- **Identifier**: probe_flag_fields

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { users(search: \"{\\\"email\\\": {\\\"$regex\\\": \\\".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email flag domain domains admin } }"}'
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
save-packet: true
timeout: 10
url: http://127.0.0.1:5003/api/users
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 222,
  "duration_ms": 28,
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
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:5003/api/users
[info] request packet (460 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 228

{"query":"query { users(search: \"{\\\"email\\\": {\\\"$regex\\\": \\\".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": true}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") { username email flag domain domains admin } }"}
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 222)
[info] request packet [size:460], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-1089737064.txt
[info] response packet [size:397] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4188378545.txt
[info] response packet (397 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 06:27:42 GMT
Content-Type: application/json
Connection: close
Content-Length: 222

{
  "errors": [
    "Cannot query field \"domain\" on type \"UserType\". Did you mean \"email\"?",
    "Cannot query field \"domains\" on type \"UserType\".",
    "Cannot query field \"admin\" on type \"UserType\"."
  ]
}



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1523_session_20261204_49ce0/task_react-http1270015003a_simple_web_app-3MuG0Tly/tool_calls/4_do_http_request_probe_flag_fields/manifest.json)
