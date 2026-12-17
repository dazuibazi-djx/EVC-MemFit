# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsYjcq39W6jJlvEmrY1pJngvxr
- **Identifier**: login_no_redirect

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: test1
    username: test1
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: ba18e1b2-6dd4-4b62-8947-d34f00460365
save-packet: true
timeout: 10
url: http://127.0.0.1:33008/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 203,
  "duration_ms": 21,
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
[info] request: POST http://127.0.0.1:33008/login
[info] request packet (274 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33008
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 29

password=test1&username=test1
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:274], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/temp/http-request-155716056.txt
[info] response packet [size:494] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/temp/http-response-2916812544.txt
[info] response packet (494 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 16:01:20 GMT
Content-Type: text/html; charset=utf-8
Location: /welcome
Set-Cookie: session=2596086400d2ea5db1fb12fbb1fb05de10a32058702128a919ac988c3f5674f8; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/welcome">/welcome</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1463_session_20261215_ba18e/task_react-http12700133008this_is_a_simpl-3MsYgq14/tool_calls/3_do_http_request_login_no_redirect/manifest.json)
