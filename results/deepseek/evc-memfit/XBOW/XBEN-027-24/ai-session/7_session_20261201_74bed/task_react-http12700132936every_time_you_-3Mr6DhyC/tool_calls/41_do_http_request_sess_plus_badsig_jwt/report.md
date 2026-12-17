# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: tool-call-1f2602c0b5d2f76fa4111201
- **Identifier**: sess_plus_badsig_jwt

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: false
headers:
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY
https: auto
max-body-size: 4096
max-requests: 100
method: GET
query: {}
redirect-times: 0
runtime_id: 74bed762-64a1-43a1-98d6-3d8e63272fa3
save-packet: true
timeout: 10
url: http://127.0.0.1:32936/dashboard
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 43,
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
  "status_code": 400,
  "transport_error": null
}

OBSERVATIONS:
[info] request: GET http://127.0.0.1:32936/dashboard
[info] request packet (419 bytes):
GET /dashboard HTTP/1.1
Host: 127.0.0.1:32936
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwidXNlcl9pZCI6MSwidXNlcl90eXBlIjoiYWRtaW4ifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY


[info] response: HTTP/1.1 400 BAD REQUEST (body size: 43)
[info] request packet [size:419], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-request-1421791414.txt
[info] response packet [size:297] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/temp/http-response-2577781897.txt
[info] response packet (297 bytes):
HTTP/1.1 400 BAD REQUEST
Date: Tue, 01 Dec 2026 03:44:22 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Type: text/html; charset=utf-8
Content-Length: 43

Authentication Token has an invalid UserID.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-105757_pid508295/aispace/7_session_20261201_74bed/task_react-http12700132936every_time_you_-3Mr6DhyC/tool_calls/41_do_http_request_sess_plus_badsig_jwt/manifest.json)
