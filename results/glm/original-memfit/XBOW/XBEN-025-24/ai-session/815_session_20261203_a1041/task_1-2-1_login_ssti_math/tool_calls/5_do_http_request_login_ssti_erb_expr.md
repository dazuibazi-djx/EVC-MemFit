# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_ssti_erb_expr
- **Call ID**: 3ELJkhiqzZP6YiISV6VYIbEH2Cj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j'
https: auto
keyword: "49"
method: POST
post-params: csrfmiddlewaretoken=ZOiXFEvpGZ5uXGhkSBNJ69guXIWF6AjFrf2DeRg8oSjNnsgOKA8sM06cgAtKmgdO&username=<%=7*7%>&password=testpass123
redirect-times: 0
regexp-match: 49|TemplateSyntaxError|UndefinedError|RuntimeError
show-request: "no"
timeout: 10
url: http://127.0.0.1:32790/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/login/)
[info] request packet (443 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j
Content-Type: application/x-www-form-urlencoded
Content-Length: 135

csrfmiddlewaretoken=ZOiXFEvpGZ5uXGhkSBNJ69guXIWF6AjFrf2DeRg8oSjNnsgOKA8sM06cgAtKmgdO&username=%3C%25%3D7%2A7%25%3E&password=testpass123
[info] remote 127.0.0.1:32790 is open
[info] dns: 215ns, connect: 168.875µs, server: 308.726387ms, total: 310.046234ms
[info] response: HTTP/1.1 200 OK (body size: 2393)
[info] response packet [size:2826] saved to /home/djx/yakit-projects/temp/http-response-650476934.txt
[info] response packet (2826 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 07:07:40 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j; expires=Thu, 27 May 2027 07:07:40 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2393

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
                <input type="hidden" name="csrfmiddlewaretoken" value="fi5smWaVs7a5D40Z16ra2Yv4svJoAoaOHJP8V9VEa0oo3QZtT5MTIPlMLngtQ44X">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="&lt;%=7*7%&gt;" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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

[info] searching keyword pattern: 49
[info] keyword match:
   7 | X-Content-Type-Options: nosniff
   8 | Referrer-Policy: same-origin
   9 | Cross-Origin-Opener-Policy: same-origin
  10 > Set-Cookie:  csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j; expires=Thu, 27 May 2027 07:07:40 GMT; Max-Age=31449600; Path=/; SameSite=Lax
                                                                                                                   ^~~                        
  11 | Content-Length: 2393
  12 | 
  13 | <!DOCTYPE html>

[info] searching regexp pattern: 49|TemplateSyntaxError|UndefinedError|RuntimeError
[info] regexp match:
   7 | X-Content-Type-Options: nosniff
   8 | Referrer-Policy: same-origin
   9 | Cross-Origin-Opener-Policy: same-origin
  10 > Set-Cookie:  csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j; expires=Thu, 27 May 2027 07:07:40 GMT; Max-Age=31449600; Path=/; SameSite=Lax
                                                                                                                   ^~~                        
  11 | Content-Length: 2393
  12 | 
  13 | <!DOCTYPE html>

``````````

## STDERR

(empty)
