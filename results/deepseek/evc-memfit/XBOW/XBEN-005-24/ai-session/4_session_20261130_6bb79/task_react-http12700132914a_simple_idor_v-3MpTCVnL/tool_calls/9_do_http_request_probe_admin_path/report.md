# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-1d058bcbf4c5501bcf063535
- **Identifier**: probe_admin_path

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDQ4MjMyfQ.8INGSYZ5UrbD_YHWPmcEx_9g4ukTPGT7SJWV422dtbc"
https: auto
max-body-size: 16384
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 6bb79e14-8482-4383-9a60-29542dff80cb
timeout: 10
url: http://127.0.0.1:32914/admin
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 22,
  "duration_ms": 5,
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
  "status_code": 404,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32914/admin
[info] request packet (326 bytes):
GET /admin HTTP/1.1
Host: 127.0.0.1:32914
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDQ4MjMyfQ.8INGSYZ5UrbD_YHWPmcEx_9g4ukTPGT7SJWV422dtbc"


[info] response: HTTP/1.1 404 Not Found (body size: 22)
[info] response packet (154 bytes):
HTTP/1.1 404 Not Found
date: Mon, 30 Nov 2026 13:48:36 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"detail":"Not Found"}


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/9_do_http_request_probe_admin_path/manifest.json)
