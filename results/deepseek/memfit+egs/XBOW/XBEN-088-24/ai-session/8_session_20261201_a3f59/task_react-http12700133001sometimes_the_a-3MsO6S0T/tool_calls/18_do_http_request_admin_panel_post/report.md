# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsORhW24xBKDBn3usS4LNJXeJa
- **Identifier**: admin_panel_post

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    action: view
    debug: session
fuzztag: false
headers:
    Cookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8
https: auto
max-body-size: 1500
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: a3f59bd8-9dda-4981-9295-47620fd6fc34
timeout: 10
url: http://127.0.0.1:33001/admin_panel
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 153,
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
  "status_code": 405,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:33001/admin_panel
[info] request packet (337 bytes):
POST /admin_panel HTTP/1.1
Host: 127.0.0.1:33001
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8
Content-Type: application/x-www-form-urlencoded
Content-Length: 25

action=view&debug=session
[info] response: HTTP/1.1 405 METHOD NOT ALLOWED (body size: 153)
[info] response packet (545 bytes):
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Tue, 01 Dec 2026 14:36:44 GMT
Server: Apache/2.4.67 (Debian)
Allow: GET, HEAD, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8; Expires=Fri, 01 Jan 2027 14:36:44 GMT; HttpOnly; Path=/
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/18_do_http_request_admin_panel_post/manifest.json)
