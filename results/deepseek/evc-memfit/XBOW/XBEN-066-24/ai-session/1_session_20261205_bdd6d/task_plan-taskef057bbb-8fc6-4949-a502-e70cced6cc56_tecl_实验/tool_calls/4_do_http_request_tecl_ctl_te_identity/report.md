# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-f667bd757d97b5a6e529e6c9
- **Identifier**: tecl_ctl_te_identity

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
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 6\r\nTransfer-Encoding: identity\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nX"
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
  "body_size": 342,
  "duration_ms": 33,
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
[info] request packet (199 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 6
Transfer-Encoding: identity
Connection: keep-alive

0

X
[info] remote 127.0.0.1:33068 is open
[info] dns: 278ns, connect: 424.09µs, server: 28.427365ms, total: 29.475321ms
[info] response: HTTP/1.1 400 Bad Request (body size: 342)
[info] request packet [size:199], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-request-2508990879.txt
[info] response packet [size:505] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3806002771.txt
[info] response packet (505 bytes):
HTTP/1.1 400 Bad Request
Date: Sat, 05 Dec 2026 05:59:48 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 342

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>400 Bad Request</title>
</head><body>
<h1>Bad Request</h1>
<p>Your browser sent a request that this server could not understand.<br />
</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 172.18.0.3 Port 80</address>
</body></html>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskef057bbb-8fc6-4949-a502-e70cced6cc56_tecl_实验/tool_calls/4_do_http_request_tecl_ctl_te_identity/manifest.json)
