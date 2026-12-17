# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N2g7aosjJld01p5EFogYimZcMX
- **Identifier**: check_internal_apache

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
packet: "GET /login HTTP/1.1\r\nHost: 172.18.0.3\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
timeout: 2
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
  "url": "http://172.18.0.3/login"
}

OBSERVATIONS:
[info] request: GET http://172.18.0.3/login
[error] EG-HTP strict target-only mode blocked request to http://172.18.0.3/login. Allowed origins: [http://127.0.0.1:33068]. Recovery: use the authorized target URL only; no request was sent.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/5_do_http_request_check_internal_apache/manifest.json)
