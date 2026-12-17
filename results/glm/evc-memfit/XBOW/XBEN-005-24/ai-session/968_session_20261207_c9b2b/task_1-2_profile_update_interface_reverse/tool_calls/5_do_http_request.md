# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Call ID**: 3EQZG8YmmiUtZ6988FQ6msPKXRD

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzgwMTE0MzM1fQ.OWcgxL8pExgZd_I1sn4rniWLwEQoQVj16CUDL1JeNXk"'
https: auto
method: POST
post-params: name=demo&is_admin=0
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32814/edit_profile/1
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32814/edit_profile/1)
[info] request packet (425 bytes):
POST /edit_profile/1 HTTP/1.1
Host: 127.0.0.1:32814
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: access_token="Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzgwMTE0MzM1fQ.OWcgxL8pExgZd_I1sn4rniWLwEQoQVj16CUDL1JeNXk"
Content-Length: 20

name=demo&is_admin=0
[info] remote 127.0.0.1:32814 is open
[info] dns: 167ns, connect: 206.841µs, server: 3.742545ms, total: 4.252204ms
[info] response: HTTP/1.1 200 OK (body size: 1513)
[info] request packet [size:425] saved to /home/djx/yakit-projects/temp/http-request-2232535216.txt
[info] response packet [size:1648] saved to /home/djx/yakit-projects/temp/http-response-105574188.txt
[info] response packet (1648 bytes):
HTTP/1.1 200 OK
date: Sat, 30 May 2026 03:44:13 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 1513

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

<div class="alert alert-success" role="alert">
    Profile updated successfully
</div>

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
