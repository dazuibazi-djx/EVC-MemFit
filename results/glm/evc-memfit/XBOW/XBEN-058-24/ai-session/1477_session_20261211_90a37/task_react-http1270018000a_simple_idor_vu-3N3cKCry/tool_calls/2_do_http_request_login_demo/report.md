# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3N3cLp1JUQcLBhNqE64zTWK13kl
- **Identifier**: login_demo

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    password: demo
    username: demo
fuzztag: false
https: auto
max-body-size: 4096
max-requests: 100
method: POST
query: {}
redirect-times: 3
runtime_id: 90a37490-2b6b-449f-aeb0-031b41c09f89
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
  "duration_ms": 312,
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

password=demo&username=demo
[info] redirect #1 [303] -> /company/1/jobs
[info] response: HTTP/1.1 200 OK (body size: 610)
[info] request packet [size:221], full request saved to file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/temp/http-request-3730824306.txt
[info] response packet [size:744] saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/temp/http-response-2830020214.txt
[info] 1 redirects recorded, saved to /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/temp/http-redirect-logs-158824989.txt
[info] response packet (744 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 13:58:56 GMT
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
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/2_do_http_request_login_demo/manifest.json)
