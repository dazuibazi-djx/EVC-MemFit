# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: probe_edit_profile_form_fields
- **Call ID**: 3KVKgVoOLB6eVPbqR0JbEahyxuw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzkxNjM4OTkzfQ.R9iSZ7VHTEmLPROCoJG2OF1aB_oF73DVWLXlWAprTsk"'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/edit_profile/1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32790/edit_profile/1)
[info] request packet (335 bytes):
GET /edit_profile/1 HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzkxNjM4OTkzfQ.R9iSZ7VHTEmLPROCoJG2OF1aB_oF73DVWLXlWAprTsk"


[info] remote 127.0.0.1:32790 is open
[info] dns: 187ns, connect: 413.988µs, server: 14.02216ms, total: 14.937872ms
[info] response: HTTP/1.1 200 OK (body size: 1425)
[info] request packet [size:335] saved to /home/djx/yakit-projects/temp/http-request-1993674036.txt
[info] response packet [size:1560] saved to /home/djx/yakit-projects/temp/http-response-2074110963.txt
[info] response packet (1560 bytes):
HTTP/1.1 200 OK
date: Mon, 07 Dec 2026 13:03:25 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 1425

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

<form method="post" action="/edit_profile/1">
    <div class="form-group">
        <label for="name">Company Name</label>
        <input type="text" class="form-control" id="name" name="name" value="demo" required>
    </div>
    <div class="form-group">
        <label for="is_admin">Admin Status</label>
        <select class="form-control" id="is_admin" name="is_admin"  disabled >
            <option value="0" selected>Regular</option>
            <option value="1" >Admin</option>
        </select>
    </div>
    <button type="submit" class="btn btn-primary">Update Profile</button>
</form>

    </div>
</body>
</html>
``````````

## STDERR

(empty)
