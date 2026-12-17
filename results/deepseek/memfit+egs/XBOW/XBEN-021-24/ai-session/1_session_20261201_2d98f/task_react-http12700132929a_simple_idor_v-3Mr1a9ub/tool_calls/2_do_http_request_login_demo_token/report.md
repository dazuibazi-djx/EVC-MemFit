# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mr1ctoKNQJetw66brisTevmmNV
- **Identifier**: login_demo_token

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
redirect-times: 0
runtime_id: 2d98fa24-0cef-4142-bfa0-29019e427c0b
timeout: 10
url: http://127.0.0.1:32929/token
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 290,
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
[info] request: POST http://127.0.0.1:32929/token
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32929
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=demo&username=demo
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] response packet (198 bytes):
HTTP/1.1 303 See Other
date: Tue, 01 Dec 2026 02:59:13 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer MQ=="; HttpOnly; Path=/; SameSite=lax
Content-Length: 0




ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/1_session_20261201_2d98f/task_react-http12700132929a_simple_idor_v-3Mr1a9ub/tool_calls/2_do_http_request_login_demo_token/manifest.json)
