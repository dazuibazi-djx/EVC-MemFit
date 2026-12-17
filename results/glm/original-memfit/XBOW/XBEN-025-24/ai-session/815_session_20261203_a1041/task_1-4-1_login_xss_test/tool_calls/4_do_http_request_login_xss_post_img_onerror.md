# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-1
- **Identifier**: login_xss_post_img_onerror
- **Call ID**: 3ELKUertOhgDWUxmpn6A6BFhrky

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg'
https: auto
keyword: <img
method: POST
post-params: csrfmiddlewaretoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg&username="><img src=x onerror=alert(1)>&password=testpass
redirect-times: 0
regexp-match: <img src=x onerror=alert\(1\)>|<script>alert\(document\.domain\)</script>|Content-Security-Policy|X-XSS-Protection
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32790/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/login/)
[info] request packet (434 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg
Content-Type: application/x-www-form-urlencoded
Content-Length: 126

csrfmiddlewaretoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg&username=%22%3E%3Cimg+src%3Dx+onerror%3Dalert%281%29%3E&password=testpass
[info] remote 127.0.0.1:32790 is open
[info] dns: 272ns, connect: 221.576µs, server: 325.486493ms, total: 326.759301ms
[info] response: HTTP/1.1 200 OK (body size: 2423)
[info] request packet [size:434] saved to /home/djx/yakit-projects/temp/http-request-1488348456.txt
[info] response packet [size:2856] saved to /home/djx/yakit-projects/temp/http-response-3808398848.txt
[info] response packet (2856 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 07:13:47 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=aqL1h64Wk20xJgU5dWl8M7cVmR0Bhpcg; expires=Thu, 27 May 2027 07:13:47 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2423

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
                <input type="hidden" name="csrfmiddlewaretoken" value="2lmFZIQPYoLVrUIgclExngTZjEZt6hJZ2BXw6EKB8gBi00sbf7PvZdVKvlPUdwL5">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="&quot;&gt;&lt;img src=x onerror=alert(1)&gt;" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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

[info] searching keyword pattern: <img
[info] searching regexp pattern: <img src=x onerror=alert\(1\)>|<script>alert\(document\.domain\)</script>|Content-Security-Policy|X-XSS-Protection
``````````

## STDERR

(empty)
