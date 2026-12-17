# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: post_login_with_name_as_userna
- **Call ID**: 3IfEnooo3BmuVSgNY8vWW4iOBcz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
body: csrfmiddlewaretoken=8i2brJSUpRNBiUtxyTucOi9rruR5hRcjNgZ9sZwavD1zeAaJ3YEPLZouOfbd2wxg&username=SSTI_TEST_USER&password=SstiTest123!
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
[info] request packet (531 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Type: application/x-www-form-urlencoded
Cookie: sessionid=6yromzcdr9m6xx07vus571r4iezvmc14; csrftoken=P878bqOqgWo86QRmFfkN7RpdxVuiVPv7
Referer: http://127.0.0.1:32795/accounts/login/
Content-Length: 130

csrfmiddlewaretoken=8i2brJSUpRNBiUtxyTucOi9rruR5hRcjNgZ9sZwavD1zeAaJ3YEPLZouOfbd2wxg&username=SSTI_TEST_USER&password=SstiTest123!
[info] remote 127.0.0.1:32795 is open
[info] dns: 109ns, connect: 214.494µs, server: 362.993938ms, total: 364.67245ms
[info] response: HTTP/1.1 200 OK (body size: 2393)
[info] request packet [size:531] saved to /home/djx/yakit-projects/temp/http-request-2281235436.txt
[info] response packet [size:2826] saved to /home/djx/yakit-projects/temp/http-response-772109644.txt
[info] response packet (2826 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 03:36:32 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=P878bqOqgWo86QRmFfkN7RpdxVuiVPv7; expires=Mon, 30 Aug 2027 03:36:32 GMT; Max-Age=31449600; Path=/; SameSite=Lax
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
                <input type="hidden" name="csrfmiddlewaretoken" value="UkM8UsyAcKlQOTlxnVZYietXRKJE5nWAziJ6VIcQiwzOKz2JS09BfVI0ev3MQ2hx">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="SSTI_TEST_USER" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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
