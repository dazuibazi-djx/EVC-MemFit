# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: get_jobs_after_admin_escalatio
- **Call ID**: 3IcazbiR9IcJRMdWF3ocAtDqVAf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzg4MDY4MjIyfQ.D57dj0gFegckLJyprbOLhLgXkYyqK8Ss6KCxaGolA20"'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32777/company/1/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32777/company/1/jobs)
[info] request packet (335 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32777
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzg4MDY4MjIyfQ.D57dj0gFegckLJyprbOLhLgXkYyqK8Ss6KCxaGolA20"


[info] remote 127.0.0.1:32777 is open
[info] dns: 155ns, connect: 255.349µs, server: 8.812998ms, total: 9.752757ms
[info] response: HTTP/1.1 200 OK (body size: 1069)
[info] request packet [size:335] saved to /home/djx/yakit-projects/temp/http-request-259390795.txt
[info] response packet [size:1204] saved to /home/djx/yakit-projects/temp/http-response-2609939929.txt
[info] response packet (1204 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:09:32 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 1069

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Jobs</title>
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
        
<h2>Jobs for Company 1</h2>
<ul class="list-group">
    
    <li class="list-group-item">
        <p>demo Job 1:demo Job 1 Description</p>
    </li>
    
    <li class="list-group-item">
        <p>secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}</p>
    </li>
    
</ul>

    </div>
</body>
</html>
``````````

## STDERR

(empty)
