# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-4
- **Identifier**: fresh_reg_step1_ssti_probe
- **Call ID**: 3KoMvDrdPbq18SMG0X4bJkfcUIb

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz'
https: auto
method: POST
post-params: csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ&name={{%207*7%20}}&password=Str0ngPass!23
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step1/)
[info] request packet (459 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz
Content-Type: application/x-www-form-urlencoded
Content-Length: 142

csrfmiddlewaretoken=Eh5HsydYv1NkMeA5NunR9B4bRhFnWAlrQvBPAooah87XXZiJCE4jGOK7GQCoR8KQ&name=%7B%7B%25207%2A7%2520%7D%7D&password=Str0ngPass%2123
[info] remote 127.0.0.1:32842 is open
[info] dns: 171ns, connect: 280.225µs, server: 7.757836ms, total: 9.025131ms
[info] response: HTTP/1.1 200 OK (body size: 2447)
[info] response packet [size:2880] saved to /home/djx/yakit-projects/temp/http-response-2660347374.txt
[info] response packet (2880 bytes):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 06:48:16 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz; expires=Sat, 16 Oct 2027 06:48:16 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2447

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
                <input type="hidden" name="csrfmiddlewaretoken" value="PttsrNlkma727sn1pFCrzfYHm2rzJsV91HZAzDww8hrFid5FePjT6sEDbBoAE0ky">
                <div class="form-group">
                    <label for="id_name">Name:</label>
                    <input type="text" class="form-control is-invalid" id="id_name" name="name" value="{{%207*7%20}}">                    
                    
                     <div class="invalid-feedback">The name cannot contain the &quot;%&quot; symbol.</div>
                    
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
