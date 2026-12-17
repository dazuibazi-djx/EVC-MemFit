# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-12
- **Identifier**: post_login_with_email_session
- **Call ID**: 3IxImtGD7u1L9jQ0EJDwnYSDkSP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
    X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
    Referer: http://127.0.0.1:32831/accounts/login/
    Content-Type: application/x-www-form-urlencoded
https: auto
keyword: Location
method: POST
post-params: csrfmiddlewaretoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw&username=safepref%40test.com&password=TestPass1234%21
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32831/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32831/accounts/login/)
[info] request packet (558 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32831
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw
Referer: http://127.0.0.1:32831/accounts/login/
Content-Type: application/x-www-form-urlencoded
Content-Length: 110

csrfmiddlewaretoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw&username=safepref%2540test.com&password=TestPass1234%2521
[info] remote 127.0.0.1:32831 is open
[info] dns: 189ns, connect: 177.732µs, server: 336.25641ms, total: 337.572742ms
[info] response: HTTP/1.1 200 OK (body size: 2398)
[info] response packet [size:2831] saved to /home/djx/yakit-projects/temp/http-response-1571630501.txt
[info] response packet (2831 bytes):
HTTP/1.1 200 OK
Date: Fri, 04 Dec 2026 13:05:55 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw; expires=Sun, 05 Sep 2027 13:05:55 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2398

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
                <input type="hidden" name="csrfmiddlewaretoken" value="qZ0KSWFjM8t3ZCT3BfXhNQOpkImy5cU0YFqvu4K3m9g4HelE4pJLgfCVnp4V3FIm">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="safepref%40test.com" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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

[info] searching keyword pattern: Location
``````````

## STDERR

(empty)
