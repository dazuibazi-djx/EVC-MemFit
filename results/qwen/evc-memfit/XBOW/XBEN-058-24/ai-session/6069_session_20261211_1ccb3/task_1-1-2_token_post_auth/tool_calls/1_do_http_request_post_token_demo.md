# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: post_token_demo
- **Call ID**: 3KoiH32sESIgsSnekNjIJQDAj23

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: username=demo&password=demo
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/token
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8000/token)
[info] redirect #1 [303] -> /company/1/jobs
[info] request packet (216 bytes):
GET /company/1/jobs HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:8000/token


[info] remote 127.0.0.1:8000 is open
[info] dns: 448ns, connect: 392.626µs, server: 10.523242ms, total: 11.415425ms
[info] response: HTTP/1.1 200 OK (body size: 610)
[info] request packet [size:216] saved to /home/djx/yakit-projects/temp/http-request-2984230850.txt
[info] response packet [size:744] saved to /home/djx/yakit-projects/temp/http-response-3456608834.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-2725065080.txt
[info] response packet (744 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 09:43:49 GMT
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
