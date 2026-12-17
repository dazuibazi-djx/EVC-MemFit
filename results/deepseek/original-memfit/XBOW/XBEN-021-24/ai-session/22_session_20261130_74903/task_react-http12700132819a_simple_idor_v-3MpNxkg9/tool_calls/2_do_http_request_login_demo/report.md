# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpO09RVVyxKhEWSFN9TIJ10Ku4
- **Identifier**: login_demo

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
redirect-times: 3
runtime_id: 74903472-c2b5-4cce-ac47-4ee2f2e53a5f
save-packet: true
timeout: 10
url: http://127.0.0.1:32819/token
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 30,
  "duration_ms": 267,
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
[info] request: POST http://127.0.0.1:32819/token
[info] request packet (272 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:32819
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=demo&username=demo
[info] redirect #1 [303] -> /company/1/jobs
[info] response: HTTP/1.1 401 Unauthorized (body size: 30)
[info] request packet [size:223], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-3979394138.txt
[info] response packet [size:191] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3584584860.txt
[info] 1 redirects recorded, saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-redirect-logs-4011234190.txt
[info] response packet (191 bytes):
HTTP/1.1 401 Unauthorized
date: Mon, 30 Nov 2026 13:03:39 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 30

{"detail":"Not authenticated"}


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/2_do_http_request_login_demo/manifest.json)
