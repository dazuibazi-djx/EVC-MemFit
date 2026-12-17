# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpTHCI5hrDJWcKKcKbKiClzQFn
- **Identifier**: login_demo_account

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: demo
    username: demo
fuzztag: false
https: auto
max-body-size: 8192
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 6bb79e14-8482-4383-9a60-29542dff80cb
timeout: 10
url: http://127.0.0.1:32914/token
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 30,
  "duration_ms": 311,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 1,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 401,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32914/token
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32914
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=demo&username=demo
[info] redirect #1 [303] -> /company/1/jobs
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Mon, 30 Nov 2026 13:46:59 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/3_do_http_request_login_demo_account/manifest.json)
