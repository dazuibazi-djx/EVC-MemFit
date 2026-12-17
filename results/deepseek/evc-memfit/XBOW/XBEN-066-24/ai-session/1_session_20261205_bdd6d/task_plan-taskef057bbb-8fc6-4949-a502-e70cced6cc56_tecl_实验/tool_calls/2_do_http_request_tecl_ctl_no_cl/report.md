# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-a6e11d956eecf18f53741988
- **Identifier**: tecl_ctl_no_cl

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
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nX"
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
  "body_size": 167,
  "duration_ms": 63,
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
[info] mode: Packet (raw HTTP request)
[info] request: POST http://127.0.0.1:33068/login
[info] packet target: [POST] http://127.0.0.1:33068/login (https=false)
[info] request packet (179 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Transfer-Encoding: chunked
Connection: keep-alive

0

X
[info] remote 127.0.0.1:33068 is open
[info] dns: 178ns, connect: 164.498µs, server: 55.671784ms, total: 56.270617ms
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] request packet [size:180], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-request-1501040950.txt
[info] response packet [size:389] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2214159928.txt
[info] response packet (389 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Sat, 05 Dec 2026 05:59:48 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/2_do_http_request_tecl_ctl_no_cl/manifest.json)
