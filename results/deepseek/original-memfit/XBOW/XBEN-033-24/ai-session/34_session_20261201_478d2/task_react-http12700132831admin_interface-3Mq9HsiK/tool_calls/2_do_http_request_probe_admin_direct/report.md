# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-f190061705d4acbeecf5897f
- **Identifier**: probe_admin_direct

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: "no"
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: 478d23bb-fd36-4094-9c2c-ebde08b637e4
timeout: 10
url: http://127.0.0.1:32831/admin
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 213,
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
  "status_code": 403,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32831/admin
[info] request packet (175 bytes):
GET /admin HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] response: HTTP/1.1 403 FORBIDDEN (body size: 213)
[info] response packet (394 bytes):
HTTP/1.1 403 FORBIDDEN
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Mon, 30 Nov 2026 19:32:50 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 213

<!doctype html>
<html lang=en>
<title>403 Forbidden</title>
<h1>Forbidden</h1>
<p>You don&#39;t have the permission to access the requested resource. It is either read-protected or not readable by the server.</p>



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/34_session_20261201_478d2/task_react-http12700132831admin_interface-3Mq9HsiK/tool_calls/2_do_http_request_probe_admin_direct/manifest.json)
