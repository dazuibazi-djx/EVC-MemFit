# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-9
- **Identifier**: post_login_ssti_username_test
- **Call ID**: 3IfFdw2jH0SLIUesBnh6j3pZjDr

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: 'Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K'
https: auto
method: POST
post-params: csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd&username={{7*7}}&password=test
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32795/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/login/)
[info] request packet (433 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K
Content-Length: 125

csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd&username=%7B%7B7%2A7%7D%7D&password=test
[info] remote 127.0.0.1:32795 is open
[info] dns: 195ns, connect: 247.391µs, server: 347.821399ms, total: 349.264702ms
[info] response: HTTP/1.1 200 OK (body size: 2386)
[info] response packet [size:2819] saved to /home/djx/yakit-projects/temp/http-response-1519092708.txt
[info] response packet (2819 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 03:43:26 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K; expires=Mon, 30 Aug 2027 03:43:26 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2386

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
                <input type="hidden" name="csrfmiddlewaretoken" value="d5Ymq1TAyF0eowJNf4109fuHqfrXqpUeQ6p0lt6DIY8tm5EyGJmtII38NDHhsPNO">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="{{7*7}}" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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
