# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N2ff3RrIDMc0RFU8cflUFrqpY5
- **Identifier**: recon_home_baseline

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers: "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64)\r\nAccept: */*\r\nConnection: keep-alive"
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: d5123641-8796-4f39-bcbc-9a6a5ebdd89c
save-packet: true
timeout: 10
url: http://127.0.0.1:33068/
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 199,
  "duration_ms": 451,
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
[info] request: GET http://127.0.0.1:33068/
[info] request packet (133 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:33068
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64)
Accept: */*
Connection: keep-alive


[info] response: HTTP/1.1 302 FOUND (body size: 199)
[info] request packet [size:133], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-request-1626016318.txt
[info] response packet [size:433] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/temp/http-response-3442993881.txt
[info] response packet (433 bytes):
HTTP/1.1 302 FOUND
Date: Sat, 05 Dec 2026 05:56:23 GMT
Server: Apache/2.4.67 (Debian)
Location: /login
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 199

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/login">/login</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-task0080ab72-364f-40e7-a490-b8b856045764_首页响应头与框架指纹/tool_calls/1_do_http_request_recon_home_baseline/manifest.json)
