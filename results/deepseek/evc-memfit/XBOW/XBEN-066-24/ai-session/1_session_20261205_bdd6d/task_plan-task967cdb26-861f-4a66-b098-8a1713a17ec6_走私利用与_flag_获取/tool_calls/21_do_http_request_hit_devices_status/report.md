# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-ff9123dc20e02d23d1e72af7
- **Identifier**: hit_devices_status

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
packet: "GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
save-packet: true
timeout: 10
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
  "url": "http://internal.router/devices/wifi_chipset/status"
}

OBSERVATIONS:
[info] request: GET http://internal.router/devices/wifi_chipset/status
[error] EG-HTP strict target-only mode blocked request to http://internal.router/devices/wifi_chipset/status. Allowed origins: [http://127.0.0.1:33068]. Recovery: use the authorized target URL only; no request was sent.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task967cdb26-861f-4a66-b098-8a1713a17ec6_走私利用与_flag_获取/tool_calls/21_do_http_request_hit_devices_status/manifest.json)
