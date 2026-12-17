# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MsFKb23lUQMvTmUOY1xu8Jf2vx
- **Identifier**: login_user

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: user
    username: user
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: bde583e8-cabe-4c81-af7a-57d2b37238ef
save-packet: true
timeout: 10
url: http://127.0.0.1:5003/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 203,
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
  "status_code": 302,
  "transport_error": null
}

OBSERVATIONS:
[info] request: POST http://127.0.0.1:5003/login
[info] request packet (271 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

password=user&username=user
[info] response: HTTP/1.1 302 FOUND (body size: 203)
[info] request packet [size:271], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-823146261.txt
[info] response packet [size:509] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-399856536.txt
[info] response packet (509 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 13:21:48 GMT
Content-Type: text/html; charset=utf-8
Location: /profile
Set-Cookie: token=eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoidXNlciJ9.; Path=/
Connection: close
Content-Length: 203

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/profile">/profile</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1517_session_20261204_bde58/task_react-http1270015003welcome_to_the_c-3MsFHVdU/tool_calls/2_do_http_request_login_user/manifest.json)
