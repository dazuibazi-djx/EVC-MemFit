# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-6e6a58bb418a7020a8e9338c
- **Identifier**: sqli_false_control

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"query":"query { jobs(jobType: \"zzz-nonexistent\") { id name type description } }"}'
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
runtime_id: 2250d864-1537-4f7e-a147-5114ad837cc0
timeout: 10
url: http://127.0.0.1:32947/graphql/
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 22,
  "duration_ms": 7,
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
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:32947/graphql/
[info] request packet (316 bytes):
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32947
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Content-Length: 85

{"query":"query { jobs(jobType: \"zzz-nonexistent\") { id name type description } }"}
[info] response: HTTP/1.1 200 OK (body size: 22)
[info] response packet (147 bytes):
HTTP/1.1 200 OK
date: Tue, 01 Dec 2026 05:24:38 GMT
server: uvicorn
content-type: application/json
Content-Length: 22

{"data": {"jobs": []}}


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/18_session_20261201_2250d/task_react-http12700132947a_simple_sqli_o-3MrJDeC2/tool_calls/7_do_http_request_sqli_false_control/manifest.json)
