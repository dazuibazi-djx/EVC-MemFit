# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5QIkWbB3RY958DW4mTZmowvDb
- **Identifier**: login_normal_account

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
https: auto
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
  "duration_ms": 164,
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
[info] request: POST http://127.0.0.1:5003/login
[info] request packet (303 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 59

password=Passw0rd%212026&submit=Login&username=raideruser01
[info] response: HTTP/1.1 302 FOUND (body size: 227)
[info] request packet [size:303], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-3494373223.txt
[info] response packet [size:698] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2194349776.txt
[info] response packet (698 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:19:31 GMT
Content-Type: text/html; charset=utf-8
Location: /raideruser01/drafts
Vary: Cookie
Set-Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA; HttpOnly; Path=/
Connection: close
Content-Length: 227

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/raideruser01/drafts">/raideruser01/drafts</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/2_do_http_request_login_normal_account/manifest.json)
