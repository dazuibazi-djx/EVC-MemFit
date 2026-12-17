# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: post_register_form
- **Call ID**: 3JUPFG2NUuVJpkRinekoC2p9VUy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
https: auto
method: POST
post-params: username=testuser1&password=Test%40123456&confirm_password=Test%40123456&submit=Sign+Up
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:5003/register
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:5003/register)
[info] redirect #1 [302] -> /
[info] request packet (338 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:5003
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:5003/register
Cookie: session=eyJfZmxhc2hlcyI6W3siIHQiOlsic3VjY2VzcyIsIlJlZ2lzdHJhdGlvbiBzdWNjZXNzZnVsISJdfV19.aqzYtw.8Ki2CFZ-lFtUMmsALZUDizYr0OQ


[info] remote 127.0.0.1:5003 is open
[info] dns: 388ns, connect: 459.56µs, server: 6.33954ms, total: 17.654163ms
[info] response: HTTP/1.1 200 OK (body size: 1837)
[info] request packet [size:338] saved to /home/djx/yakit-projects/temp/http-request-694663485.txt
[info] response packet [size:2123] saved to /home/djx/yakit-projects/temp/http-response-994009871.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-842413677.txt
[info] response packet (2123 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.6 Python/3.8.17
Date: Fri, 04 Dec 2026 06:22:47 GMT
Content-Type: text/html; charset=utf-8
Vary: Cookie
Set-Cookie: session=eyJfZnJlc2giOmZhbHNlfQ.aqzYtw.cOw0VPrJNNp6VMC1yVznmPFlYfg; HttpOnly; Path=/
Connection: close
Content-Length: 1837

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
        
            
                
                    <div class="alert alert-success">Registration successful!</div>
                
            
        
        
    <h2>Login</h2>
    <form method="POST" action="/login">
        
        <div class="form-group">
            <label class="form-control-label" for="username">Username</label>
            <input class="form-control form-control-lg" id="username" maxlength="20" minlength="2" name="username" required type="text" value="">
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
