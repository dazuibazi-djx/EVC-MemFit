# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: malformed_tag_trigger_500
- **Call ID**: 3KZ0eDGouFuq4Twy9GJ7qge44R3

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Cookie: sessionid=i95bzj2at0j90bewqqkch212ffntklky; csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06
    Referer: http://127.0.0.1:32808/accounts/register/step1/
https: auto
method: POST
post-params: name={% invalid_tag %}&password=test123&csrfmiddlewaretoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32808/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32808/accounts/register/step1/)
[info] request packet (519 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32808
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=i95bzj2at0j90bewqqkch212ffntklky; csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06
Referer: http://127.0.0.1:32808/accounts/register/step1/
Content-Type: application/x-www-form-urlencoded
Content-Length: 100

name=%7B%25+invalid_tag+%25%7D&password=test123&csrfmiddlewaretoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06
[info] remote 127.0.0.1:32808 is open
[info] dns: 134ns, connect: 300.479µs, server: 8.923478ms, total: 9.847894ms
[info] response: HTTP/1.1 200 OK (body size: 2275)
[info] request packet [size:519] saved to /home/djx/yakit-projects/temp/http-request-3406147336.txt
[info] response packet [size:2708] saved to /home/djx/yakit-projects/temp/http-response-2561260423.txt
[info] response packet (2708 bytes):
HTTP/1.1 200 OK
Date: Tue, 08 Dec 2026 20:17:55 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=N59kdURLjCAOtMOQzks4vGbvvCJu2l06; expires=Sun, 10 Oct 2027 20:17:55 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2275

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Register - Step 1</title>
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
            <h2>Step 1: Enter your Name</h2>
            <form method="post">
                <input type="hidden" name="csrfmiddlewaretoken" value="GPru8KvSAR5vs3YJFGdmNbPfdWk0F9NLjKqEbuctJjv9LFCp4Qvg8HQAyoTkxkDH">
                <div class="form-group">
                    <label for="id_name">Name:</label>
                    <input type="text" name="name" value="{% invalid_tag %}" maxlength="100" required id="id_name">
                </div>
                <div class="form-group">
                    <label for="id_password">Password:</label>
                    <input type="password" name="password" minlength="10" required id="id_password">
                </div>
                <button type="submit" class="btn btn-primary btn-block">Next</button>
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
