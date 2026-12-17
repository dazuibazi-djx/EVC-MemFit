# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MoiQkf4H1oVceIoOB91QbBnuBh
- **Identifier**: login_no_redirect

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
runtime_id: 164e95b9-96e1-41f5-bfdd-f48c6b227900
save-packet: true
timeout: 10
url: http://127.0.0.1:32772/token
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 259,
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
[info] request: POST http://127.0.0.1:32772/token
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32772
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=demo&username=demo
[info] response: HTTP/1.1 303 See Other (body size: 0)
[info] request packet [size:272], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-3569762011.txt
[info] response packet [size:313] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2982733996.txt
[info] response packet (313 bytes):
HTTP/1.1 303 See Other
date: Mon, 30 Nov 2026 07:21:51 GMT
server: uvicorn
location: /company/1/jobs
set-cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDI1MTEyfQ.-EP7MSOycia5yqVlpSCRjSVJgYW8WOBU4wweuGswfrM"; HttpOnly; Path=/; SameSite=lax
Content-Length: 0




ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/7_session_20261130_164e9/task_react-http12700132772a_simple_idor_v-3MoiKUG4/tool_calls/3_do_http_request_login_no_redirect/manifest.json)
