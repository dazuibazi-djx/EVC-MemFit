# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq95RdGBB9GSuVvvZjMVcnAAfo
- **Identifier**: login_john

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: password123
    username: john
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: a4b7cd3d-d154-45f9-98f4-b4bd3e4b0dc2
save-packet: true
timeout: 10
url: http://127.0.0.1:32830/login
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 207,
  "duration_ms": 28,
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
[info] request: POST http://127.0.0.1:32830/login
[info] request packet (279 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32830
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 34

password=password123&username=john
[info] response: HTTP/1.1 302 FOUND (body size: 207)
[info] request packet [size:279], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-1468356103.txt
[info] response packet [size:521] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3703652045.txt
[info] response packet (521 bytes):
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.6 Python/3.8.20
Date: Mon, 30 Nov 2026 19:30:49 GMT
Content-Type: text/html; charset=utf-8
Location: /dashboard
Vary: Cookie
Set-Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.aw3O6Q.7-YYcFoGIng7NEHCXTxv9-cW8SI; HttpOnly; Path=/
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/dashboard">/dashboard</a>. If not, click the link.



ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/33_session_20261201_a4b7c/task_react-http12700132830johns_password_-3Mq92d4D/tool_calls/2_do_http_request_login_john/manifest.json)
