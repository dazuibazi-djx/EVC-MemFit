# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3ETVSaxRoCInAgmacUa5KjodTS1

## Parameters

Parameter generation took **0.61s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32833/",
    "method": "GET",
    "show-request": "yes",
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32833/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32833/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32833
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32833 is open
[info] dns: 211ns, connect: 298.089µs, server: 2.589784ms, total: 3.562723ms
[info] response: HTTP/1.1 200 OK (body size: 1258)
[info] request packet [size:170] saved to /home/djx/yakit-projects/temp/http-request-3227027104.txt
[info] response packet [size:1393] saved to /home/djx/yakit-projects/temp/http-response-52360831.txt
[info] response packet (1393 bytes):
HTTP/1.1 200 OK
date: Sun, 31 May 2026 04:42:29 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 1258

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Login</title>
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
        

    </div>
    <div class="content">
        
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
``````````

## STDERR

(empty)
