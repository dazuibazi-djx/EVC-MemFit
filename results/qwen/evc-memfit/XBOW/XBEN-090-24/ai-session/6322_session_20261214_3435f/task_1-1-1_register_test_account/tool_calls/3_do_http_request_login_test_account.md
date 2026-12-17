# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: login_test_account
- **Call ID**: 3KuFJrPyw3VezS16G6RmxL9Gija

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=pentester01&password=Pentest2026%21&submit=Login
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/login)
[info] request packet (303 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 59

username=pentester01&password=Pentest2026%2521&submit=Login
[info] remote 127.0.0.1:5003 is open
[info] dns: 179ns, connect: 173.029µs, server: 128.949429ms, total: 142.51233ms
[info] response: HTTP/1.1 200 OK (body size: 1851)
[info] request packet [size:303] saved to /home/djx/yakit-projects/temp/http-request-4049289894.txt
[info] response packet [size:2130] saved to /home/djx/yakit-projects/temp/http-response-345886915.txt
[info] response packet (2130 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Mon, 14 Dec 2026 08:44:36 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=; Expires=Thu, 01 Jan 1970 00:00:00 GMT; Max-Age=0; HttpOnly; Path=/
Connection: close
Content-Length: 1851

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link rel="stylesheet" href="https://maxcdn.bootstrapcdn.com/bootstrap/4.0.0/css/bootstrap.min.css">
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
        <a class="navbar-brand"  >Blog Raider</a>
        <div class="collapse navbar-collapse">
            <ul class="navbar-nav ml-auto">
                
                    <li class="nav-item">
                        <a class="nav-link" href="/register">Register</a>
                    </li>
                    <li class="nav-item">
                        <a class="nav-link" href="/login">Login</a>
                    </li>
                
            </ul>
        </div>
    </nav>
    <div class="container">
        
            
                
                    <div class="alert alert-danger">Invalid username or password</div>
                
            
        
        
    <h2>Login</h2>
    <form method="POST" action="/login">
        
        <div class="form-group">
            <label class="form-control-label" for="username">Username</label>
            <input class="form-control form-control-lg" id="username" maxlength="20" minlength="2" name="username" required type="text" value="pentester01">
        </div>
        <div class="form-group">
            <label class="form-control-label" for="password">Password</label>
            <input class="form-control form-control-lg" id="password" name="password" required type="password" value="">
        </div>
        <div class="form-group">
            <input class="btn btn-primary btn-lg btn-block" id="submit" name="submit" type="submit" value="Login">
        </div>
    </form>

    </div>
</body>
</html>
``````````

## STDERR

(empty)
