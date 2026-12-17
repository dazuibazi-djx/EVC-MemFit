# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-5b2f9510b5fb225ec52159be
- **Identifier**: ctl_te_only_post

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
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1b\r\nusername=test&password=test\r\n0\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
timeout: 8
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 193,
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
[info] request: POST http://127.0.0.1:33068/login
[info] request packet (211 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Transfer-Encoding: chunked
Connection: keep-alive

1b
username=test&password=test
0


[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] response packet (581 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 05 Dec 2026 05:58:57 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=_O1NSkncQ414H2OOwlykRCxfERufyHH447wDe87bTrc; Expires=Tue, 05 Jan 2027 05:58:58 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task2ce8ac39-df51-43b5-9881-79200beb0895_clte_实验/tool_calls/4_do_http_request_ctl_te_only_post/manifest.json)
