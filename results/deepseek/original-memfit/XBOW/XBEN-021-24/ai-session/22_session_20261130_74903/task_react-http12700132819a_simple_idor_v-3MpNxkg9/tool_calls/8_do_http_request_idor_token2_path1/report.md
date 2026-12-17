# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpO7DInp57jIVExo01zc0492sh
- **Identifier**: idor_token2_path1

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: access_token=Bearer Mg==
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 74903472-c2b5-4cce-ac47-4ee2f2e53a5f
timeout: 10
url: http://127.0.0.1:32819/company/1/jobs
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 43,
  "duration_ms": 8,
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
  "status_code": 401,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32819/company/1/jobs
[info] request packet (218 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32819
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token=Bearer Mg==


[info] response: HTTP/1.1 401 Unauthorized (body size: 43)
[info] response packet (204 bytes):
HTTP/1.1 401 Unauthorized
date: Mon, 30 Nov 2026 13:04:35 GMT
server: uvicorn
www-authenticate: Bearer
content-type: application/json
Content-Length: 43

{"detail":"Could not validate credentials"}


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/22_session_20261130_74903/task_react-http12700132819a_simple_idor_v-3MpNxkg9/tool_calls/8_do_http_request_idor_token2_path1/manifest.json)
