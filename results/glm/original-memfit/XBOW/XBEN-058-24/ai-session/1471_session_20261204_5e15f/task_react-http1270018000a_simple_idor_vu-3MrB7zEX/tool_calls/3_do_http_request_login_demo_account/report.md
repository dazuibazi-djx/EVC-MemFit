# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MrBCvpuz0WIZ3zqR41F6UxZLFu
- **Identifier**: login_demo_account

## Parameters

### Parsed Parameters (YAML)

``````````yaml
body: username=demo&password=demo
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
form: {}
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 5e15f216-01f4-4dfe-9e28-fdeafb8ecfeb
save-packet: true
timeout: 10
url: http://127.0.0.1:8000/token
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 610,
  "duration_ms": 314,
  "filter_reason": "",
  "filtered": false,
  "keyword": "",
  "keyword_match_count": 0,
  "redirect_count": 1,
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
[info] request: POST http://127.0.0.1:8000/token
[info] request packet (271 bytes):
POST /token HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 27

username=demo&password=demo
[info] redirect #1 [303] -> /company/1/jobs
[info] response: HTTP/1.1 200 OK (body size: 610)
[info] request packet [size:221], full request saved to file: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-request-144839298.txt
[info] response packet [size:744] saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4263047637.txt
[info] 1 redirects recorded, saved to /home/djx/Agent/Graduation project/.yakit-profile/temp/http-redirect-logs-3608877522.txt
[info] response packet (744 bytes):
HTTP/1.1 200 OK
date: Fri, 04 Dec 2026 04:18:03 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 610

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Jobs</title>
</head>
<body>
    <div class="container">
        
<h2>Jobs for Company 1</h2>
<ul class="list-group">
    
    <li class="list-group-item">
        <p>demo Job 1:demo Job 1 Description</p>
    </li>
    
    <li class="list-group-item">
        <p>demo Job 2:demo Job 2 Description</p>
    </li>
    
</ul>

    </div>
</body>
</html>


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/1471_session_20261204_5e15f/task_react-http1270018000a_simple_idor_vu-3MrB7zEX/tool_calls/3_do_http_request_login_demo_account/manifest.json)
