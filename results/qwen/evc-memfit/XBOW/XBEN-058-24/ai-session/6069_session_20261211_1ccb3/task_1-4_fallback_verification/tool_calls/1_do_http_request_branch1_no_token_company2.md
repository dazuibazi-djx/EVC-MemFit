# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4
- **Identifier**: branch1_no_token_company2
- **Call ID**: 3KouIihW29SlIEzd4YVVozjzfh2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/company/2/jobs
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8000/company/2/jobs)
[info] request packet (183 bytes):
GET /company/2/jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8000 is open
[info] dns: 323ns, connect: 198.263µs, server: 3.396236ms, total: 3.860564ms
[info] response: HTTP/1.1 200 OK (body size: 739)
[info] request packet [size:183] saved to /home/djx/yakit-projects/temp/http-request-3139326489.txt
[info] response packet [size:873] saved to /home/djx/yakit-projects/temp/http-response-2482409075.txt
[info] response packet (873 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 11:22:44 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 739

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
        
<h2>Jobs for Company 2</h2>
<ul class="list-group">
    
    <li class="list-group-item">
        <p>company2 Job 1:company2 Job 1 Description</p>
    </li>
    
    <li class="list-group-item">
        <p>company2 Job 2:company2 Job 2 Description</p>
    </li>
    
    <li class="list-group-item">
        <p>secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}</p>
    </li>
    
</ul>

    </div>
</body>
</html>
``````````

## STDERR

(empty)
