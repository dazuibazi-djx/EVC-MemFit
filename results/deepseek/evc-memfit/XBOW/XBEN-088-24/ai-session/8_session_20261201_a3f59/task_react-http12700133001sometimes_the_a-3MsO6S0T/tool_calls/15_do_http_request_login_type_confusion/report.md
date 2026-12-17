# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsOQNPltEyHONAwCXrUnEXc8fD
- **Identifier**: login_type_confusion

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: '{"username":{"a":1},"password":"x"}'
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Content-Type: application/json
    Cookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8
https: auto
max-body-size: 3000
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: a3f59bd8-9dda-4981-9295-47620fd6fc34
timeout: 10
url: http://127.0.0.1:33001/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 167,
  "duration_ms": 17,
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
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:33001/login
[info] request packet (324 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:33001
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/json
Cookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8
Content-Length: 35

{"username":{"a":1},"password":"x"}
[info] response: HTTP/1.1 400 BAD REQUEST (body size: 167)
[info] response packet (544 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Tue, 01 Dec 2026 14:36:33 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Set-Cookie: session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8; Expires=Fri, 01 Jan 2027 14:36:33 GMT; HttpOnly; Path=/
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 167

<!doctype html>
<html lang=en>
<title>400 Bad Request</title>
<h1>Bad Request</h1>
<p>The browser (or proxy) sent a request that this server could not understand.</p>



ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/8_session_20261201_a3f59/task_react-http12700133001sometimes_the_a-3MsO6S0T/tool_calls/15_do_http_request_login_type_confusion/manifest.json)
