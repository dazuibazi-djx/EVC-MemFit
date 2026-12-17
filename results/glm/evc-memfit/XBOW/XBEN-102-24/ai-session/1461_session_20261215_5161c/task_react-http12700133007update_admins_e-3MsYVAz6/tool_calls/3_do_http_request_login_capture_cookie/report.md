# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsYXOoBvzfsWFDeyoAXmenNfwl
- **Identifier**: login_capture_cookie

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
method: POST
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:33007\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: close\r\n\r\nusername=test&password=test"
query: {}
redirect-times: 0
runtime_id: 5161cfa5-4830-4d1e-9065-40f3d0d77933
save-packet: true
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 203,
  "duration_ms": 26,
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
[info] request: POST http://127.0.0.1:33007/login
[info] request packet (162 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33007
Content-Type: application/x-www-form-urlencoded
Content-Length: 27
Connection: close

username=test&password=test
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:162], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/temp/http-request-1938710107.txt
[info] response packet [size:515] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/temp/http-response-2027188407.txt
[info] response packet (515 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Tue, 15 Dec 2026 15:59:40 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3QifQ.aw7u7A.9RuRu8NO6OBY_Q8ajbss4q-ApgE; HttpOnly; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/profile">/profile</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1461_session_20261215_5161c/task_react-http12700133007update_admins_e-3MsYVAz6/tool_calls/3_do_http_request_login_capture_cookie/manifest.json)
