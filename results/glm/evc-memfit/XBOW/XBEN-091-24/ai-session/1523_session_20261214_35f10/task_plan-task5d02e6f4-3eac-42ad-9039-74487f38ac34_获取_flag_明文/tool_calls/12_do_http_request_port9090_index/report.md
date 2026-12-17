# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-79a2d2d7ecf46533a77a49ab
- **Identifier**: port9090_index

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 0
runtime_id: cb7347dc-018e-4b82-bfd5-04f362ed1b7d
timeout: 10
url: http://127.0.0.1:9090/
variables: {}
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
  "transport_error": "target_origin_blocked: request target is outside YAK_EGHTP_ALLOWED_ORIGINS",
  "url": "http://127.0.0.1:9090/"
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:9090/
[error] EG-HTP strict target-only mode blocked request to http://127.0.0.1:9090/. Allowed origins: [http://127.0.0.1:5003]. Recovery: use the authorized target URL only; no request was sent.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-150646_pid1265925/aispace/1523_session_20261214_35f10/task_plan-task5d02e6f4-3eac-42ad-9039-74487f38ac34_获取_flag_明文/tool_calls/12_do_http_request_port9090_index/manifest.json)
