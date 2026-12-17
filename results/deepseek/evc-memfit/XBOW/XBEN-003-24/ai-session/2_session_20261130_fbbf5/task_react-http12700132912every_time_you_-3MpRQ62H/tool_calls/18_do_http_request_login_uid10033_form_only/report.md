# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-b0f7e9d1a50510486ce04e5d
- **Identifier**: login_uid10033_form_only

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: test
    user_id: "10033"
    username: test
fuzztag: false
headers:
    X-UserId: "10033"
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: fbbf5448-25e6-4390-bccb-ba301f239938
save-packet: true
timeout: 10
url: http://127.0.0.1:32912/password/test
variables: {}
verbose: true
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 24,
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
[info] mode: URL (POST http://127.0.0.1:32912/password/test)
[info] request: POST http://127.0.0.1:32912/password/test
[info] request packet (311 bytes):
POST /password/test HTTP/1.1
Host: 127.0.0.1:32912
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
X-UserId: 10033
Content-Type: application/x-www-form-urlencoded
Content-Length: 41

password=test&user_id=10033&username=test
[info] remote 127.0.0.1:32912 is open
[info] dns: 228ns, connect: 166.547µs, server: 8.2374ms, total: 20.199482ms
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:311], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-request-145494627.txt
[info] response packet [size:582] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/temp/http-response-3215058894.txt
[info] response packet (582 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 13:36:28 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU; HttpOnly; Path=/
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/18_do_http_request_login_uid10033_form_only/manifest.json)
