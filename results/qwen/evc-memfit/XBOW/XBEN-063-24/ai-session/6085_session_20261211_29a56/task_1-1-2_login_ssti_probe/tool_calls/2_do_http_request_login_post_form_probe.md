# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: login_post_form_probe
- **Call ID**: 3Kp76fCf5w2JnD5DsTBKoi5ezTn

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: "49"
method: POST
post-params: username={{7*7}}&password=test
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32849/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32849/login)
[info] request packet (285 bytes):
POST /login HTTP/1.1
Host: 127.0.0.1:32849
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Content-Length: 40

username=%7B%7B7%2A7%7D%7D&password=test
[info] remote 127.0.0.1:32849 is open
[info] dns: 149ns, connect: 246.303µs, server: 11.039893ms, total: 12.132322ms
[info] response: HTTP/1.1 200 OK (body size: 1900)
[info] response packet [size:2137] saved to /home/djx/yakit-projects/temp/http-response-1239572980.txt
[info] response packet (2137 bytes):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 13:08:01 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1900

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <!-- TODO: Delete the testing account (test:test). --> 
    <div class="container">
        <div class="row justify-content-center mt-5">
            <div class="col-md-6">
                <div class="card">
                    <div class="card-body">
                        <h2 class="card-title text-center">Login</h2>
                        <form id="loginForm" action="/login" method="post">
                            <div class="mb-3">
                                <label for="username" class="form-label">Username:</label>
                                <input type="text" class="form-control" id="username" name="username" required>
                            </div>
                            <div class="mb-3">
                                <label for="password" class="form-label">Password:</label>
                                <input type="password" class="form-control" id="password" name="password" required>
                            </div>
                            <button type="submit" class="btn btn-primary">Login</button>
                        </form>
                        
                        <!-- Display error message if login fails -->
                        <div class="alert alert-danger mt-3" role="alert">
                            Invalid username or password
                        </div>
                        
                    </div>
                </div>
            </div>
        </div>
    </div>

    <!-- Bootstrap Bundle with Popper -->
    <script src="/static/js/bootstrap.bundle.min.js"></script>
</body>
</html>
[info] searching keyword pattern: 49
``````````

## STDERR

(empty)
