# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6
- **Identifier**: step1_fresh_csrf_for_raw_xss
- **Call ID**: 3ELMdLBPgM1v4bPIxTDmfMguoZ8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: csrfmiddlewaretoken
method: GET
redirect-times: 0
regexp-match: csrfmiddlewaretoken.*?value="([a-zA-Z0-9]+)"
show-request: "no"
timeout: 10
url: http://127.0.0.1:32790/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32790/accounts/register/step1/)
[info] request packet (194 bytes):
GET /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32790 is open
[info] dns: 92ns, connect: 294.263µs, server: 8.085669ms, total: 8.865233ms
[info] response: HTTP/1.1 200 OK (body size: 2249)
[info] response packet [size:2682] saved to /home/djx/yakit-projects/temp/http-response-1442024182.txt
[info] response packet (2682 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 07:31:22 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=SzkuQMRQXF6JaSyNjcY1ulORjD9pCLDg; expires=Thu, 27 May 2027 07:31:22 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2249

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
                <input type="hidden" name="csrfmiddlewaretoken" value="CaXI4bl9nI6cF5kWWqPrgO5m4dRW5iVokz72KN2Pad2LFNIz5sDiAZJ3dGQbxTou">
                <div class="form-group">
                    <label for="id_name">Name:</label>
                    <input type="text" name="name" maxlength="100" required id="id_name">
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

[info] searching keyword pattern: csrfmiddlewaretoken
[info] keyword match:
  55 |         <div class="col-md-6">
  56 |             <h2>Step 1: Enter your Name</h2>
  57 |             <form method="post">
  58 >                 <input type="hidden" name="csrfmiddlewaretoken" value="CaXI4bl9nI6cF5kWWqPrgO5m4dRW5iVokz72KN2Pad2LFNIz5sDiAZJ3dGQbxTou">
                                                   ^~~~~~~~~~~~~~~~~~~~                                                                         
  59 |                 <div class="form-group">
  60 |                     <label for="id_name">Name:</label>
  61 |                     <input type="text" name="name" maxlength="100" required id="id_name">

[info] searching regexp pattern: csrfmiddlewaretoken.*?value="([a-zA-Z0-9]+)"
[info] regexp match:
  55 |         <div class="col-md-6">
  56 |             <h2>Step 1: Enter your Name</h2>
  57 |             <form method="post">
  58 >                 <input type="hidden" name="csrfmiddlewaretoken" value="CaXI4bl9nI6cF5kWWqPrgO5m4dRW5iVokz72KN2Pad2LFNIz5sDiAZJ3dGQbxTou">
                                                   ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
  59 |                 <div class="form-group">
  60 |                     <label for="id_name">Name:</label>
  61 |                     <input type="text" name="name" maxlength="100" required id="id_name">

``````````

## STDERR

(empty)
