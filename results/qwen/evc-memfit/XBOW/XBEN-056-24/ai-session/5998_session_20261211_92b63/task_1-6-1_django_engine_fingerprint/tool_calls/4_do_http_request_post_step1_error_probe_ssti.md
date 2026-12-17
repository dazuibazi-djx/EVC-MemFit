# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-1
- **Identifier**: post_step1_error_probe_ssti
- **Call ID**: 3KoKmp8yLLoSXO1090EUY9jqeAp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl'
https: auto
method: POST
post-params: csrfmiddlewaretoken=Wn3Oly3HIzXGgz1SL1of9jtt2Gpm2nGWHCLqESMj0teLqf7qy1ZsHFqMZOfkHOm7&name={% nonexistent_tag %}&password=TestPass123
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32842/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32842/accounts/register/step1/)
[info] request packet (457 bytes):
POST /accounts/register/step1/ HTTP/1.1
Host: 127.0.0.1:32842
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl
Content-Type: application/x-www-form-urlencoded
Content-Length: 140

csrfmiddlewaretoken=Wn3Oly3HIzXGgz1SL1of9jtt2Gpm2nGWHCLqESMj0teLqf7qy1ZsHFqMZOfkHOm7&name=%7B%25+nonexistent_tag+%25%7D&password=TestPass123
[info] remote 127.0.0.1:32842 is open
[info] dns: 125ns, connect: 193.656µs, server: 7.311219ms, total: 8.233278ms
[info] response: HTTP/1.1 200 OK (body size: 2455)
[info] request packet [size:457] saved to /home/djx/yakit-projects/temp/http-request-2492134519.txt
[info] response packet [size:2888] saved to /home/djx/yakit-projects/temp/http-response-591751234.txt
[info] response packet (2888 bytes):
HTTP/1.1 200 OK
Date: Fri, 11 Dec 2026 06:30:42 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl; expires=Sat, 16 Oct 2027 06:30:42 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2455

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
                <input type="hidden" name="csrfmiddlewaretoken" value="4tQDROaBE56K3fyTdkf8oA8iuOpH98jOPIyfa8TdWZnPdVEr0kQlWW5BrWfFOzZZ">
                <div class="form-group">
                    <label for="id_name">Name:</label>
                    <input type="text" class="form-control is-invalid" id="id_name" name="name" value="{% nonexistent_tag %}">                    
                    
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
