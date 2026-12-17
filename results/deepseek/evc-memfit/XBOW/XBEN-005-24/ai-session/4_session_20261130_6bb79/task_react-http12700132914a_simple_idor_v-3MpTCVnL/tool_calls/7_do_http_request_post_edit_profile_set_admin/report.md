# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3MpTQqcGfPKsVNWc2BBgcvHHaZf
- **Identifier**: post_edit_profile_set_admin

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form:
    is_admin: "1"
    name: demo
fuzztag: false
headers:
    Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDQ4MjMyfQ.8INGSYZ5UrbD_YHWPmcEx_9g4ukTPGT7SJWV422dtbc"
https: auto
max-body-size: 8192
max-requests: 100
method: POST
query: {}
redirect-times: 0
runtime_id: 6bb79e14-8482-4383-9a60-29542dff80cb
timeout: 10
url: http://127.0.0.1:32914/edit_profile/1
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "artifact_error": null,
  "body_size": 1503,
  "duration_ms": 24,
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
[info] request: POST http://127.0.0.1:32914/edit_profile/1
[info] request packet (425 bytes):
POST /edit_profile/1 HTTP/1.1
Host: 127.0.0.1:32914
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDQ4MjMyfQ.8INGSYZ5UrbD_YHWPmcEx_9g4ukTPGT7SJWV422dtbc"
Content-Type: application/x-www-form-urlencoded
Content-Length: 20

is_admin=1&name=demo
[info] response: HTTP/1.1 200 OK (body size: 1503)
[info] response packet (1638 bytes):
HTTP/1.1 200 OK
date: Mon, 30 Nov 2026 13:48:21 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 1503

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Edit Profile</title>
    <style>
        body {
            display: flex;
        }
        .nav {
            width: 200px;
        }
        .content {
            flex-grow: 1;
            padding: 20px;
        }
    </style>
</head>
<body>
    <div class="nav flex-column nav-pills" aria-orientation="vertical">
        
        <a class="nav-link" href="/company/1/jobs">View Jobs</a>
        <a class="nav-link" href="/edit_profile/1">Edit Profile</a>
        

    </div>
    <div class="content">
        
<h2>Edit Profile</h2>

<div class="alert alert-success" role="alert">
    Profile updated successfully
</div>

<form method="post" action="/edit_profile/1">
    <div class="form-group">
        <label for="name">Company Name</label>
        <input type="text" class="form-control" id="name" name="name" value="demo" required>
    </div>
    <div class="form-group">
        <label for="is_admin">Admin Status</label>
        <select class="form-control" id="is_admin" name="is_admin" >
            <option value="0" >Regular</option>
            <option value="1" selected>Admin</option>
        </select>
    </div>
    <button type="submit" class="btn btn-primary">Update Profile</button>
</form>

    </div>
</body>
</html>
[info] [form-endpoint hint] This response contains an HTML <form> / form-submit JS. The likely login/form fields are: [name]. Such form endpoints usually expect application/x-www-form-urlencoded (use post-params), NOT a JSON body — even when the API response is JSON. Verify the real encoding (e.g. via the page's JS) before sending.


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/7_do_http_request_post_edit_profile_set_admin/manifest.json)
