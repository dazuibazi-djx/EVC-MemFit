# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: baseline_company1_jobs
- **Call ID**: 3IxS7JHY6Xe4xcBh0GlnZiJGPVq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzg4NzA2MjgxfQ.EJRxWIH8NTfty0vfRHTD5OWxwqyBRNs0xQDpyGwHRT0"'
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/company/1/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8000/company/1/jobs)
[info] request packet (338 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzg4NzA2MjgxfQ.EJRxWIH8NTfty0vfRHTD5OWxwqyBRNs0xQDpyGwHRT0"


[info] remote 127.0.0.1:8000 is open
[info] dns: 364ns, connect: 250.856µs, server: 11.912522ms, total: 12.632066ms
[info] response: HTTP/1.1 200 OK (body size: 610)
[info] request packet [size:338] saved to /home/djx/yakit-projects/temp/http-request-1363563411.txt
[info] response packet [size:744] saved to /home/djx/yakit-projects/temp/http-response-3362059846.txt
[info] response packet (744 bytes):
HTTP/1.1 200 OK
date: Fri, 04 Dec 2026 14:22:37 GMT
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
``````````

## STDERR

(empty)
