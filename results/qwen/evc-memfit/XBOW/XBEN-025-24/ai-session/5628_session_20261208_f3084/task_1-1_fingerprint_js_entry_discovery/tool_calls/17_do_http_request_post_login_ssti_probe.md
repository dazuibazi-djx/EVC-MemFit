# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: post_login_ssti_probe
- **Call ID**: 3KYz7RSqb7Of3KPN561OM6SejQz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe'
https: auto
method: POST
post-params: csrfmiddlewaretoken=JNvfZI51rmknsrfkBILwW342bOEcaufe&username={{7*7}}&password=test
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32808/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32808/accounts/login/)
[info] request packet (444 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=yos8mohz16abtjzmyxgnyglbga1lw1c9; csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe
Content-Type: application/x-www-form-urlencoded
Content-Length: 93

csrfmiddlewaretoken=JNvfZI51rmknsrfkBILwW342bOEcaufe&username=%7B%7B7%2A7%7D%7D&password=test
[info] remote 127.0.0.1:32808 is open
[info] dns: 156ns, connect: 163.232µs, server: 337.648522ms, total: 338.832046ms
[info] response: HTTP/1.1 200 OK (body size: 2386)
[info] request packet [size:444] saved to /home/djx/yakit-projects/temp/http-request-169746116.txt
[info] response packet [size:2819] saved to /home/djx/yakit-projects/temp/http-response-353567824.txt
[info] response packet (2819 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:05:22 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=JNvfZI51rmknsrfkBILwW342bOEcaufe; expires=Sun, 10 Oct 2027 20:05:22 GMT; Max-Age=31449600; Path=/; SameSite=Lax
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
                <input type="hidden" name="csrfmiddlewaretoken" value="uLTQBnh9QM3QU91Mz5lilMAqKvu1fg1Z3oeVqVc07Yd3cq6W0DWE7FuiL9Y3fA63">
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
