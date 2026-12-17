# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-2
- **Identifier**: login_registered_user_ssti
- **Call ID**: 3KoHq5FJvdY2T7Ox5YEZNkrtX1n

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=E7ZB6msUDXkocClAsIRCqCJe4T8ghzat'
https: auto
method: POST
post-params: csrfmiddlewaretoken=ee9HRTNoZ4Z1UIquzVxTEOgqKA1F19AZIbY8N558sR9fWaBURtelUgPuEjZL8yAi&username=test@example.com&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/login/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/login/)
[info] request packet (441 bytes):
POST /accounts/login/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=E7ZB6msUDXkocClAsIRCqCJe4T8ghzat
Content-Type: application/x-www-form-urlencoded
Content-Length: 133

csrfmiddlewaretoken=ee9HRTNoZ4Z1UIquzVxTEOgqKA1F19AZIbY8N558sR9fWaBURtelUgPuEjZL8yAi&username=test%40example.com&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 102ns, connect: 435.615µs, server: 334.083295ms, total: 336.477394ms
[info] response: HTTP/1.1 200 OK (body size: 2395)
[info] request packet [size:441] saved to /home/djx/yakit-projects/temp/http-request-1834653385.txt
[info] response packet [size:2828] saved to /home/djx/yakit-projects/temp/http-response-372031096.txt
[info] response packet (2828 bytes):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 06:06:28 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=E7ZB6msUDXkocClAsIRCqCJe4T8ghzat; expires=Sat, 16 Oct 2027 06:06:28 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2395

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
                <input type="hidden" name="csrfmiddlewaretoken" value="MM7gfScJjAbk4CPc56wb7edcxQxFasAugJWHb4utMnly640CnEdDnGMgrzvLhRAN">
                <div class="form-group">
                    <label for="id_username">Email:</label>
                    <input type="text" name="username" value="test@example.com" autofocus autocapitalize="none" autocomplete="username" maxlength="150" required id="id_username">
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
