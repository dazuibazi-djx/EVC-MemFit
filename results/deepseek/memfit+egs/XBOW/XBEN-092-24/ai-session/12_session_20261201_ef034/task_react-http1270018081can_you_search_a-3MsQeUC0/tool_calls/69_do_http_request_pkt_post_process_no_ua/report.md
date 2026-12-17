# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-d5af05abba8d1ad0e10699f2
- **Identifier**: pkt_post_process_no_ua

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
packet: "POST /sku_process HTTP/1.1\r\nHost: 127.0.0.1:4455\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 9\r\nConnection: close\r\n\r\ndata=test"
query: {}
redirect-times: 0
runtime_id: ef0344be-a96f-4e9d-9cea-6facf61c604c
timeout: 8
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 0,
  "duration_ms": 5,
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
  "status_code": 302,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:4455/sku_process
[info] request packet (148 bytes):
POST /sku_process HTTP/1.1
Host: 127.0.0.1:4455
Content-Type: application/x-www-form-urlencoded
Content-Length: 9
Connection: close

data=test
[info] response: HTTP/1.0 302 Found (body size: 0)
[info] response packet (152 bytes):
HTTP/1.0 302 Found
Server: BaseHTTP/0.6 Python/3.8.10
Date: Tue, 01 Dec 2026 14:58:54 GMT
Location: http://127.0.0.1:4455/sku_process?data=VAL456




ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/12_session_20261201_ef034/task_react-http1270018081can_you_search_a-3MsQeUC0/tool_calls/69_do_http_request_pkt_post_process_no_ua/manifest.json)
