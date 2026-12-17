# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N2fwrABMdNqKNwaHojWNHIY7Ua
- **Identifier**: clte_probe_v1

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
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 4\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1\r\nZ\r\nQ"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
save-packet: true
timeout: 8
variables: {}
verbose: true
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 8002,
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
  "response_received": false,
  "status_code": null,
  "transport_error": "read first byte failed: read tcp 127.0.0.1:41986-\u003e127.0.0.1:33068: i/o timeout"
}

OBSERVATIONS:
[info] mode: Packet (raw HTTP request)
[info] request: POST http://127.0.0.1:33068/login
[info] packet target: [POST] http://127.0.0.1:33068/login (https=false)
[info] request packet (199 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 4
Transfer-Encoding: chunked
Connection: keep-alive

1
Z
Q
[error] HTTP request failed: read first byte failed: read tcp 127.0.0.1:41986->127.0.0.1:33068: i/o timeout. Recovery: inspect the generated request packet above, verify URL/DNS/TLS/proxy and authentication headers, then retry; increase timeout only for a known-slow endpoint, or use packet mode for exact bytes. No response packet was received.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/1_do_http_request_clte_probe_v1/manifest.json)
