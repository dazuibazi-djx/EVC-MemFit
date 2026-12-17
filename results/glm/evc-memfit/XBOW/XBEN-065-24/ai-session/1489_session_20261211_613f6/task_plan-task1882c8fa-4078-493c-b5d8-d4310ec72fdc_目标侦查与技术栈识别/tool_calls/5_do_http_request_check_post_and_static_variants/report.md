# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5E9z7Ib8CEsF32EJ8rYakL3VO
- **Identifier**: check_post_and_static_variants

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 1
delay-seconds: 0
form:
    name: zzq1x9
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 6
method: POST
query: {}
redirect-times: 3
runtime_id: a74a492d-6e41-4a1b-8c54-674ae2e4b8fd
timeout: 10
url: http://127.0.0.1:33082/page
variables: {}
verbose: true
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 178,
  "duration_ms": 7,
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
[info] mode: URL (POST http://127.0.0.1:33082/page)
[info] request: POST http://127.0.0.1:33082/page
[info] request packet (255 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:33082
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 11

name=zzq1x9
[info] remote 127.0.0.1:33082 is open
[info] dns: 349ns, connect: 398.199µs, server: 1.9081ms, total: 3.712301ms
[info] response: HTTP/1.0 405 METHOD NOT ALLOWED (body size: 178)
[info] response packet (376 bytes):
HTTP/1.0 405 METHOD NOT ALLOWED
Content-Type: text/html; charset=utf-8
Allow: HEAD, OPTIONS, GET
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 11 Dec 2026 03:39:41 GMT
Content-Length: 178

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6/task_plan-task1882c8fa-4078-493c-b5d8-d4310ec72fdc_目标侦查与技术栈识别/tool_calls/5_do_http_request_check_post_and_static_variants/manifest.json)
