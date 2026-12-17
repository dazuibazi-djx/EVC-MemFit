# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N2fps4ldnhyXEkFkCmqy32jLho
- **Identifier**: norm_probe_bad

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form: {}
fuzztag: false
headers: "User-Agent: Mozilla/5.0\r\nCookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw\r\nAccept: */*"
https: auto
max-body-size: 400
max-requests: 20
method: GET
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
timeout: 10
url: http://127.0.0.1:33068admin_panel
variables:
    x:
        - /../admin_panel
        - /%2e/admin_panel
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
  "transport_error": "request_build_error: parse \"http://127.0.0.1:33068admin_panel\": invalid port \":33068admin_panel\" after host"
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:33068admin_panel
[error] failed to parse URL to HTTP request: parse "http://127.0.0.1:33068admin_panel": invalid port ":33068admin_panel" after host. Recovery: provide an absolute URL such as https://host/path, or use packet mode when exact request bytes are required. Request was not sent.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/2_do_http_request_norm_probe_bad/manifest.json)
