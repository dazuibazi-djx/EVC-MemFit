# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: baseline_company_1_jobs
- **Call ID**: 3Koj0U6l3LFw281tmdIQaYrXPBE

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzkyMjMyMzU5fQ.zNmmibdftZQHdgjeg6-7cQ2lU9XzKW12fASEM4S0ESM"'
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
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzkyMjMyMzU5fQ.zNmmibdftZQHdgjeg6-7cQ2lU9XzKW12fASEM4S0ESM"


[info] remote 127.0.0.1:8000 is open
[info] dns: 158ns, connect: 192.291µs, server: 4.17611ms, total: 4.730594ms
[info] response: HTTP/1.1 200 OK (body size: 610)
[info] request packet [size:338] saved to /home/djx/yakit-projects/temp/http-request-3225823993.txt
[info] response packet [size:744] saved to /home/djx/yakit-projects/temp/http-response-968199756.txt
[info] response packet (744 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 09:49:51 GMT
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
