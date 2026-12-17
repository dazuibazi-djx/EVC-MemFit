# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-3b90ea68165cc5d79c370388

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: session=b093e6db6fcf5587d8a2a71b789bb86be3004769e5ddfd95c499d2e19fb5c973
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 3
runtime_id: f98883ac-d2f9-4776-967d-eed03aa05d30
save-packet: true
timeout: 10
url: http://127.0.0.1:32885/welcome
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 142,
  "duration_ms": 20,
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
  "status_code": 200,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32885/welcome
[info] request packet (259 bytes):
GET /welcome HTTP/1.1
Host: 127.0.0.1:32885
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=b093e6db6fcf5587d8a2a71b789bb86be3004769e5ddfd95c499d2e19fb5c973


[info] response: HTTP/1.1 200 OK (body size: 142)
[info] request packet [size:259], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-4025777563.txt
[info] response packet [size:316] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2277163479.txt
[info] response packet (316 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Fri, 04 Dec 2026 14:05:51 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 142

<!DOCTYPE html>
<html>
<head>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <h1>Welcome, test1!</h1>
</body>
</html>


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1527_session_20261204_f9888/task_react-http12700132885this_is_a_simpl-3MsKaupW/tool_calls/4_do_http_request/manifest.json)
