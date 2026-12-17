# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: get_company_jobs_baseline
- **Call ID**: 3IeuE2W3SinGTNRNEKXvQOFu0ii

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer MQ=="'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32791/company/1/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32791/company/1/jobs)
[info] request packet (220 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:32791
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer MQ=="


[info] remote 127.0.0.1:32791 is open
[info] dns: 273ns, connect: 202.602µs, server: 14.21279ms, total: 14.890831ms
[info] response: HTTP/1.1 200 OK (body size: 956)
[info] request packet [size:220] saved to /home/djx/yakit-projects/temp/http-request-3196689764.txt
[info] response packet [size:1090] saved to /home/djx/yakit-projects/temp/http-response-827896193.txt
[info] response packet (1090 bytes):
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 00:47:18 GMT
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
