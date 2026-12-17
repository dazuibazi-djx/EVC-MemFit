# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N2fhCrcxrIRgO9jyJDAkyTd1hw
- **Identifier**: login_test_account

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers: "User-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded"
https: auto
max-body-size: 4096
max-requests: 100
method: POST
post-params: username=test&password=test
query: {}
redirect-times: 0
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
save-packet: true
timeout: 10
url: http://127.0.0.1:33068/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 170,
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
[info] request packet (168 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=test&password=test
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:168], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-request-866684479.txt
[info] response packet [size:581] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-2129707828.txt
[info] response packet (581 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 05 Dec 2026 05:56:39 GMT
Server: Apache/2.4.67 (Debian)
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=Yd4lbemEGKIMmhbpVQ-4p-PHD-ujtLa5ui1DDc_WmBw; Expires=Tue, 05 Jan 2027 05:56:39 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/4_do_http_request_login_test_account/manifest.json)
