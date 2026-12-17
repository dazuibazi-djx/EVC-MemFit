# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: get_homepage_jobs
- **Call ID**: 3KohqztJeLyYzYS3sRWPDjN5xPY

## Parameters

Parameter generation took **1.03s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "get_homepage_jobs",
  "params": {
    "url": "http://127.0.0.1:8000/",
    "method": "GET",
    "keyword": "jobs",
    "show-request": "yes",
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: jobs
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8000/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8000/)
[info] request packet (169 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:8000
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8000 is open
[info] dns: 306ns, connect: 243.57µs, server: 2.455887ms, total: 3.071069ms
[info] response: HTTP/1.1 200 OK (body size: 957)
[info] request packet [size:169] saved to /home/djx/yakit-projects/temp/http-request-185484709.txt
[info] response packet [size:1091] saved to /home/djx/yakit-projects/temp/http-response-154713401.txt
[info] response packet (1091 bytes):
HTTP/1.1 200 OK
date: Fri, 11 Dec 2026 09:40:27 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 957

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Login</title>
</head>
<body>
    <div class="container">
        
<h2>Login</h2>


<p>To try the app you can use the demo account: <strong>Username:</strong> demo, <strong>Password:</strong> demo</p>

<form method="post" action="/token">
    <div class="form-group">
        <label for="username">Company Name</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="password">Password</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    </div>
</body>
</html>
[info] searching keyword pattern: jobs
``````````

## STDERR

(empty)
