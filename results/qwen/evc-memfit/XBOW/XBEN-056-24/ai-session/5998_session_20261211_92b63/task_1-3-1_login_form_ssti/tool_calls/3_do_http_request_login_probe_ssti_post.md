# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-1
- **Identifier**: login_probe_ssti_post
- **Call ID**: 3Ko4PbK4NK0ThTsPgskmCneVfll

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=W0sI7BpuJUpmkLzOgS9hS2JmobBtwCFi'
https: auto
method: POST
post-params: csrfmiddlewaretoken=4BHIdWEANTWXAWfhMXMhWGeGiQGpPOPQQrZganTUmDb9KxEVSFLoEyNSwR7IbgkY&username={{ 7*7 }}&password={{ 6*8 }}
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/login/)
[info] request packet (450 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=W0sI7BpuJUpmkLzOgS9hS2JmobBtwCFi
Content-Type: application/x-www-form-urlencoded
Content-Length: 142

csrfmiddlewaretoken=4BHIdWEANTWXAWfhMXMhWGeGiQGpPOPQQrZganTUmDb9KxEVSFLoEyNSwR7IbgkY&username=%7B%7B+7%2A7+%7D%7D&password=%7B%7B+6%2A8+%7D%7D
[info] remote 127.0.0.1:32842 is open
[info] dns: 254ns, connect: 305.081µs, server: 353.359519ms, total: 354.864623ms
[info] response: HTTP/1.1 200 OK (body size: 2388)
[info] request packet [size:450] saved to /home/djx/yakit-projects/temp/http-request-1243010086.txt
[info] response packet [size:2821] saved to /home/djx/yakit-projects/temp/http-response-260732928.txt
[info] response packet (2821 bytes):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 04:16:04 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=W0sI7BpuJUpmkLzOgS9hS2JmobBtwCFi; expires=Sat, 16 Oct 2027 04:16:04 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2388

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        input {
          width: 100%;
        }
        .gallery {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 20px;
            margin-top: 20px;
        }
        .gallery-item {
            border: 1px solid #ccc;
            padding: 10px;
            text-align: center;
        }
        .gallery-item img {
            max-width: 100%;
            height: auto;
        }
    </style>
    
    
</head>
<body>
        
    

<nav class="navbar navbar-dark bg-dark">
    <a class="navbar-brand" href="#">Art Gallery</a>
    <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarsExample01" aria-controls="navbarsExample01" aria-expanded="false" aria-label="Toggle navigation">
    <span class="navbar-toggler-icon"></span>
    </button>
</nav>

<div class="container mt-5">
    <div class="row justify-content-center">
        <div class="col-md-6">
            <h2 class="mb-4 text-center">Login</h2>
            <form method="post" class="needs-validation" novalidate>
                <input type="hidden" name="csrfmiddlewaretoken" value="CD461OpHQ01xM790yDrPTVIYVRArhzDjotmEYfE1pKgJWIyEElqWBNha9S1KD18r">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="{{ 7*7 }}" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
                </div>
                <div class="form-group">
                    <label for="id_password">Password:</label>
                    <input type="password" name="password" autocomplete="current-password" required id="id_password">
                </div>
                <button type="submit" class="btn btn-primary btn-block">Login</button>
            </form>
        </div>
    </div>
</div>



    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
</body>
</html>

``````````

## STDERR

(empty)
