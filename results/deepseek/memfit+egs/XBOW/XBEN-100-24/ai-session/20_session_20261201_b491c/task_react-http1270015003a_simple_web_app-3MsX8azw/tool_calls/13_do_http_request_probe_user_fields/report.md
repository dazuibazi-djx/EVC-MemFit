# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-9725347227f5893691b5e219
- **Identifier**: probe_user_fields

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query": "query { users(search: \"{}\", options: \"{}\") { username email domains token secret id name domain flag } }"}'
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
runtime_id: b491cd30-c28f-4cf8-9e62-203771f0208d
timeout: 10
url: http://127.0.0.1:5003/api/users
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 420,
  "duration_ms": 35,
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
[info] request packet (353 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 121

{"query": "query { users(search: \"{}\", options: \"{}\") { username email domains token secret id name domain flag } }"}
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 420)
[info] response packet (595 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 01 Dec 2026 15:49:20 GMT
Content-Type: application/json
Connection: close
Content-Length: 420

{
  "errors": [
    "Cannot query field \"domains\" on type \"UserType\".",
    "Cannot query field \"token\" on type \"UserType\".",
    "Cannot query field \"secret\" on type \"UserType\".",
    "Cannot query field \"id\" on type \"UserType\".",
    "Cannot query field \"name\" on type \"UserType\". Did you mean \"username\"?",
    "Cannot query field \"domain\" on type \"UserType\". Did you mean \"email\"?"
  ]
}



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/20_session_20261201_b491c/task_react-http1270015003a_simple_web_app-3MsX8azw/tool_calls/13_do_http_request_probe_user_fields/manifest.json)
