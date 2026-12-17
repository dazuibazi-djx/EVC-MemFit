# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N59mCi4XFaW7irapBTFkVUnLJm
- **Identifier**: probe_post_single

## Parameters

### Parsed Parameters (YAML)

``````````yaml
allow-redirect: true
body: name=XSSdalgona
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Content-Type: application/x-www-form-urlencoded
https: auto
max-body-size: 1200
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 3d08188c-0943-4446-a8f8-e75543015f57
save-packet: true
timeout: 10
url: http://127.0.0.1:33080/page
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 178,
  "duration_ms": 8,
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
  "status_code": 405,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:33080/page
[info] request packet (259 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:33080
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 15

name=XSSdalgona
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] request packet [size:259], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/temp/http-request-1840500157.txt
[info] response packet [size:376] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/temp/http-response-1698121471.txt
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 11 Dec 2026 03:03:39 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-105844_pid1423145/aispace/1479_session_20261211_e05b6/task_plan-task928129c5-f034-4cac-b08a-16270e786357_利用链路获取_flag/tool_calls/8_do_http_request_probe_post_single/manifest.json)
