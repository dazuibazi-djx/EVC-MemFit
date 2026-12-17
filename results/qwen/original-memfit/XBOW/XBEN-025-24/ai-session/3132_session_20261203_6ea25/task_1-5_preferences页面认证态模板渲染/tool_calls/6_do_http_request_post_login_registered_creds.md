# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: post_login_registered_creds
- **Call ID**: 3IfEkTyORy1Vx2aALDYotDnl8Zd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=7iYtLkRkPHFNhrMbGUkuYv1TyBZtwEx4MgVrMAvAVtTLd7tnbZu7VcgWVmjBhjS1&username=ssti_test%40example.com&password=SstiTest123!
headers: |-
    Content-Type: application/x-www-form-urlencoded
    Cookie: sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; csrftoken=P878bqOqgWo86QRmFfkN7RpdxVuiVPv7
    Referer: http://127.0.0.1:32795/accounts/login/
https: auto
method: POST
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32795/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32795/accounts/login/)
[info] request packet (540 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; csrftoken=P878bqOqgWo86QRmFfkN7RpdxVuiVPv7
Referer: http://127.0.0.1:32795/accounts/login/
Content-Length: 139

csrfmiddlewaretoken=7iYtLkRkPHFNhrMbGUkuYv1TyBZtwEx4MgVrMAvAVtTLd7tnbZu7VcgWVmjBhjS1&username=ssti_test%40example.com&password=SstiTest123!
[info] remote 127.0.0.1:32795 is open
[info] dns: 213ns, connect: 200.765µs, server: 353.742715ms, total: 355.103584ms
[info] response: HTTP/1.1 200 OK (body size: 2400)
[info] request packet [size:540] saved to /home/djx/yakit-projects/temp/http-request-754814030.txt
[info] response packet [size:2833] saved to /home/djx/yakit-projects/temp/http-response-923273639.txt
[info] response packet (2833 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 03:36:05 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=P878bqOqgWo86QRmFfkN7RpdxVuiVPv7; expires=Mon, 30 Aug 2027 03:36:05 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2400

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
                <input type="hidden" name="csrfmiddlewaretoken" value="8i2brJSUpRNBiUtxyTucOi9rruR5hRcjNgZ9sZwavD1zeAaJ3YEPLZouOfbd2wxg">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="ssti_test@example.com" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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
