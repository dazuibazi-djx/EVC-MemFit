# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MuFLhbEKbN9w7bwID7Ppktvfvt
- **Identifier**: login_no_redirect

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 2000
max-requests: 100
method: GET
packet: "POST /login HTTP/1.1\r\nHost: 127.0.0.1:3000\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nusername=pentester01&password=Pentest123!\r\n"
query: {}
redirect-times: 0
runtime_id: 79f7c1a5-3275-4058-93f6-ca5446e312c2
save-packet: true
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 55,
  "duration_ms": 90,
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
[info] request: POST http://127.0.0.1:3000/login
[info] request packet (138 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:3000
Content-Type: application/x-www-form-urlencoded

username=pentester01&password=Pentest123!

[info] response: HTTP/1.1 302 Found (body size: 55)
[info] request packet [size:158], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-268903885.txt
[info] response packet [size:304] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2742004160.txt
[info] response packet (304 bytes):
HTTP/1.1 302 Found
X-Powered-By: Express
Location: /profile/6b0fb8c702d7756e206b3bfd
Vary: Accept
Content-Type: text/plain; charset=utf-8
Date: Wed, 02 Dec 2026 06:21:31 GMT
Connection: keep-alive
Keep-Alive: timeout=5
Content-Length: 55

Found. Redirecting to /profile/6b0fb8c702d7756e206b3bfd


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/103_session_20261202_79f7c/task_react-http1270013000getthefirst_is_a-3MuFCpHf/tool_calls/7_do_http_request_login_no_redirect/manifest.json)
