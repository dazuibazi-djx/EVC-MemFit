# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5TK1VwlBgI5iZ3DLfD56qk5hP
- **Identifier**: a16_login_capture_session_agai

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: Passw0rd!2026
    submit: Login
    username: raideruser01
fuzztag: false
headers:
    X-Probe-Note: chain-1-login
https: auto
keyword: admin_draft
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: a1f3f976-2a74-4f97-a6b3-679992fdf3f4
save-packet: true
timeout: 10
url: http://127.0.0.1:5003/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 227,
  "duration_ms": 160,
  "filter_reason": "",
  "filtered": false,
  "keyword": "admin_draft",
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
[info] request: POST http://127.0.0.1:5003/login
[info] request packet (332 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-Probe-Note: chain-1-login
Content-Type: application/x-www-form-urlencoded
Content-Length: 59

password=Passw0rd%212026&submit=Login&username=raideruser01
[info] response: HTTP/1.1 302 FOUND (body size: 227)
[info] request packet [size:332], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-683579639.txt
[info] response packet [size:698] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-1400939432.txt
[info] response packet (698 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:44:20 GMT
Content-Type: text/html; charset=utf-8
Location: /raideruser01/drafts
Vary: Cookie
Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axT2NA.UR4HJ2n47wVGykCMSrt8-9PdUls; HttpOnly; Path=/
Connection: close
Content-Length: 227

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/raideruser01/drafts">/raideruser01/drafts</a>. If not, click the link.

[info] searching keyword pattern: admin_draft
[info] keyword match: not found in response (698 bytes). The HTTP response is still shown above; verify keyword spelling/case or retry without keyword to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskd496ac26-84cc-4eaf-93f4-a92c0569191b_证据沉淀与风险上报/tool_calls/12_do_http_request_a16_login_capture_session_agai/manifest.json)
