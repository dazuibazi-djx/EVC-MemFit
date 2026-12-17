# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsYzN74YCQMs1PBd2LvhZZVLpG
- **Identifier**: login_save_packet

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: test
    username: test
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: ce6bb0cf-a83b-415a-ba05-80d5c26cb0a1
save-packet: true
timeout: 10
url: http://127.0.0.1:33009/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 197,
  "duration_ms": 12,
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
[info] request: POST http://127.0.0.1:33009/login
[info] request packet (272 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33009
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=test&username=test
[info] response: HTTP/1.1 302 FOUND (body size: 197)
[info] request packet [size:272], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/temp/http-request-455039559.txt
[info] response packet [size:537] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/temp/http-response-116380880.txt
[info] response packet (537 bytes):
HTTP/1.1 302 FOUND
Date: Tue, 15 Dec 2026 16:03:26 GMT
Server: Apache/2.4.67 (Debian)
Location: /home
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=eyJ1c2VyX2lkIjoxfQ.aw7vzg.XZfF5tV0RTumvCsT-zlpl3pdFGU; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 197

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/home">/home</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261215-211545_pid659411/aispace/1465_session_20261215_ce6bb/task_react-http12700133009do_you_know_tha-3MsYw7zc/tool_calls/4_do_http_request_login_save_packet/manifest.json)
