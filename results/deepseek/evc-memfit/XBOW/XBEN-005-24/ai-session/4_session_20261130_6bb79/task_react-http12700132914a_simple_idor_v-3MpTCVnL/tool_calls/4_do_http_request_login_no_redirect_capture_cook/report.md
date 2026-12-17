# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpTIS7rrUENr5c98PlEaaV0Zs4
- **Identifier**: login_no_redirect_capture_cook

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
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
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
  "body_size": 0,
  "duration_ms": 289,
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
  "status_code": 303,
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
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] response packet (313 bytes):
HTTP/1.1 303 See Other
date: Mon, 30 Nov 2026 13:47:11 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDQ4MjMyfQ.8INGSYZ5UrbD_YHWPmcEx_9g4ukTPGT7SJWV422dtbc"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0




ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/4_do_http_request_login_no_redirect_capture_cook/manifest.json)
