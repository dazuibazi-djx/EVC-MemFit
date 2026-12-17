# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N5QIM2SsrPGgxA2jr1kuXLl9M9
- **Identifier**: register_normal_account

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    confirm_password: Passw0rd!2026
    password: Passw0rd!2026
    submit: Sign Up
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
url: http://127.0.0.1:5003/register
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 189,
  "duration_ms": 168,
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
[info] request: POST http://127.0.0.1:5003/register
[info] request packet (341 bytes):
POST /register HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 94

confirm_password=Passw0rd%212026&password=Passw0rd%212026&submit=Sign+Up&username=raideruser01
[info] response: HTTP/1.1 302 FOUND (body size: 189)
[info] request packet [size:341], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-request-1652173100.txt
[info] response packet [size:548] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/temp/http-response-2375632709.txt
[info] response packet (548 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 05:19:27 GMT
Content-Type: text/html; charset=utf-8
Location: /
Vary: Cookie
Set-Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsic3VjY2VzcyIsIlJlZ2lzdHJhdGlvbiBzdWNjZXNzZnVsISJdfV19.axTwXw.y_GXFhiLjmtEaeVTlBK__JaMnb0; HttpOnly; Path=/
Connection: close
Content-Length: 189

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/">/</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261214-131651_pid1459893/aispace/1521_session_20261214_90254/task_plan-taskdb1684fd-7afe-4c8c-ba11-b202b0e015ce_认证面注册登录普通账号并定位草稿接口_id_参数/tool_calls/1_do_http_request_register_normal_account/manifest.json)
