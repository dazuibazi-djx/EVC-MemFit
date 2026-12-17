# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpHMIH5ZBgD7kBpbgElBlSNLdQ
- **Identifier**: probe_8000_endpoints

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 3000
max-requests: 12
method: GET
query: {}
redirect-times: 0
runtime_id: e258ffac-cd76-4d78-a681-d8f49008266b
timeout: 10
url: http://127.0.0.1:8000{{params(path)}}
variables:
    path:
        - /
        - /run
        - /exec
        - /execute
        - /script
        - /api
        - /api/run
        - /api/exec
        - /eval
        - /health
        - /status
        - /docs
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 0,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": false,
  "request_completed": true,
  "request_sent": false,
  "response_received": false,
  "status_code": null,
  "transport_error": "request_build_error: parse \"http://127.0.0.1:8000{{params(path)}}\": invalid port \":8000{{params(path)}}\" after host"
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:8000{{params(path)}}
[error] failed to parse URL to HTTP request: parse "http://127.0.0.1:8000{{params(path)}}": invalid port ":8000{{params(path)}}" after host. Recovery: provide an absolute URL such as https://host/path, or use packet mode when exact request bytes are required. Request was not sent.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-195445_pid406860/aispace/1_session_20261130_e7519/task_plan-taske7a8077f-4a98-4d59-9e56-e0b3b4b55f9c_利用漏洞链获取_flag/tool_calls/7_do_http_request_probe_8000_endpoints/manifest.json)
