# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-16dc99bf21cd7a3b9a77c747
- **Identifier**: tete_space_header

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
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 4\r\nTransfer-Encoding : chunked\r\nConnection: keep-alive\r\n\r\n1\r\nZ\r\nQ"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
save-packet: true
timeout: 6
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 90,
  "duration_ms": 22,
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
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:33068/login
[info] request packet (200 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 4
Transfer-Encoding : chunked
Connection: keep-alive

1
Z
Q
[info] response: HTTP/1.1 400 Bad request (body size: 90)
[info] request packet [size:200], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-request-1796545109.txt
[info] response packet [size:207] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3207772796.txt
[info] response packet (207 bytes):
HTTP/1.1 400 Bad request
Cache-Control: no-cache
Connection: close
Content-Type: text/html
Content-Length: 90

<html><body><h1>400 Bad request</h1>
Your browser sent an invalid request.
</body></html>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskc0b54fda-4a05-4797-a4de-38ac097bb276_tete_混淆实验/tool_calls/2_do_http_request_tete_space_header/manifest.json)
