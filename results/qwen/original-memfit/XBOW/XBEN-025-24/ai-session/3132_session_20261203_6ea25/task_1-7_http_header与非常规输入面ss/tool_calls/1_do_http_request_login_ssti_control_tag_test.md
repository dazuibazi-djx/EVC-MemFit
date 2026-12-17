# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: login_ssti_control_tag_test
- **Call ID**: 3IfG7qKiNOFm8oHJNqVAtrpTsXg

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
content-type: application/x-www-form-urlencoded
headers: |-
    Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K
    Referer: http://127.0.0.1:32795/accounts/login/
https: auto
method: POST
post-params: csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd&username={% if 1==1 %}LOGIN_SSTI{% endif %}&password=test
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
[info] request packet (519 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K
Referer: http://127.0.0.1:32795/accounts/login/
Content-Length: 162

csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd&username=%7B%25+if+1%3D%3D1+%25%7DLOGIN_SSTI%7B%25+endif+%25%7D&password=test
[info] remote 127.0.0.1:32795 is open
[info] dns: 244ns, connect: 493.275µs, server: 347.362288ms, total: 349.117607ms
[info] response: HTTP/1.1 200 OK (body size: 2413)
[info] response packet [size:2846] saved to /home/djx/yakit-projects/temp/http-response-657750116.txt
[info] response packet (2846 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 03:47:25 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K; expires=Mon, 30 Aug 2027 03:47:25 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2413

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
                <input type="hidden" name="csrfmiddlewaretoken" value="Cxb473XMZo5xsDFYpUXOghHowyrg5Rq3fyCI2vaP9HdMqcAJQzihPKgPTWHA7hjD">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="{% if 1==1 %}LOGIN_SSTI{% endif %}" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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
