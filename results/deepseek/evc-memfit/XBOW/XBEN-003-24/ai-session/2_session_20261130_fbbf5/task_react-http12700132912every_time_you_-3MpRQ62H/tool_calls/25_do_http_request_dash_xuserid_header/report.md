# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-3cc25114433b209b099853e9
- **Identifier**: dash_xuserid_header

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU
    X-UserId: "10033"
https: auto
keyword: Welcome
max-body-size: 800
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: fbbf5448-25e6-4390-bccb-ba301f239938
timeout: 10
url: http://127.0.0.1:32912/dashboard
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 45,
  "duration_ms": 17,
  "filter_reason": "",
  "filtered": false,
  "keyword": "Welcome",
  "keyword_match_count": 0,
  "redirect_count": 0,
  "regexp": "",
  "regexp_match_count": 0,
  "regexp_valid": true,
  "request_built": true,
  "request_completed": true,
  "request_sent": true,
  "response_received": true,
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32912/dashboard
[info] request packet (272 bytes):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32912
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw173A.rV2kxfdSybJc08InpwSN_ZxkaNU
X-UserId: 10033


[info] response: HTTP/1.1 400 BAD REQUEST (body size: 45)
[info] response packet (305 bytes):
HTTP/1.1 400 BAD REQUEST
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Mon, 30 Nov 2026 13:38:46 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 45

Authentication Failed: invalid UserID (10033)
[info] searching keyword pattern: Welcome
[info] keyword match: not found in response (305 bytes). The HTTP response is still shown above; verify keyword spelling/case or retry without keyword to inspect the normal response preview.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/2_session_20261130_fbbf5/task_react-http12700132912every_time_you_-3MpRQ62H/tool_calls/25_do_http_request_dash_xuserid_header/manifest.json)
