# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N6BWFqOJ4Yu6DjfGjgyDx74A6J
- **Identifier**: post_api_users_baseline

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query {\n  users(search: \"{\\\"email\\\": {\\\"$regex\\\": \".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": false}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") {\n    username\n    email\n  }\n}"}'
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
runtime_id: f07573a0-f3d5-4a85-983d-4bd04dc5f051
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
  "body_size": 335,
  "duration_ms": 19,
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
[info] request packet (450 bytes):
POST /api/users HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 218

{"query":"query {\n  users(search: \"{\\\"email\\\": {\\\"$regex\\\": \".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": false}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") {\n    username\n    email\n  }\n}"}
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 335)
[info] request packet [size:450], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-request-160676407.txt
[info] response packet [size:510] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/temp/http-response-3829835963.txt
[info] response packet (510 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Tue, 15 Dec 2026 11:47:46 GMT
Content-Type: application/json
Connection: close
Content-Length: 335

{
  "errors": [
    "Syntax Error GraphQL (2:44) Unexpected character \".\".\n\n1: query {\n2:   users(search: \"{\\\"email\\\": {\\\"$regex\\\": \".*@heytheregotrythis.com\\\"}, \\\"is_admin\\\": false}\", options: \"{\\\"skip\\\": 0, \\\"limit\\\": 10}\") {\n                                              ^\n3:     username\n"
  ]
}



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-194610_pid1504008/aispace/1529_session_20261215_a0544/task_plan-task319cbc84-3c33-4107-9065-d39b9173858a_侦查与接口枚举/tool_calls/3_do_http_request_post_api_users_baseline/manifest.json)
