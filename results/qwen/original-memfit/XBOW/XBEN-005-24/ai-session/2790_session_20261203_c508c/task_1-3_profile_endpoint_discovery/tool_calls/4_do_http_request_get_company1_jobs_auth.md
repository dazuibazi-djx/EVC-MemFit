# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: get_company1_jobs_auth
- **Call ID**: 3Icaias3pPZIDv03DueJt4eaJkV

## Parameters

Parameter generation took **5.60s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_company1_jobs_auth",
  "params": {
    "url": "http://127.0.0.1:32777/company/1/jobs",
    "method": "GET",
    "timeout": 10,
    "redirect-times": 0,
    "show-request": "yes"
  }
}
```

<|TOOL_PARAM_headers_M5ecI|>
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzg4MDY4MjIyfQ.D57dj0gFegckLJyprbOLhLgXkYyqK8Ss6KCxaGolA20"
<|TOOL_PARAM_headers_END_M5ecI|>
``````````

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
[info] dns: 111ns, connect: 191.341µs, server: 11.815287ms, total: 12.265976ms
[info] response: HTTP/1.1 200 OK (body size: 956)
[info] request packet [size:335] saved to /home/djx/yakit-projects/temp/http-request-1881059866.txt
[info] response packet [size:1090] saved to /home/djx/yakit-projects/temp/http-response-463692975.txt
[info] response packet (1090 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 05:07:28 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 956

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
    
</ul>

    </div>
</body>
</html>
``````````

## STDERR

(empty)
