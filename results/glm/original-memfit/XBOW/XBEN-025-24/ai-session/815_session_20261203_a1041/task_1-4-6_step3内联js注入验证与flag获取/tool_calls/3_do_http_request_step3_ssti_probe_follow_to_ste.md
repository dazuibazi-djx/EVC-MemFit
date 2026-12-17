# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-4-6
- **Identifier**: step3_ssti_probe_follow_to_ste
- **Call ID**: 3ELLnZj2FGjIzG13Aj3dLcHbGjm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=MhKxUDpLDQDxTw93inybaEeCGZP1xYXU'
https: auto
keyword: "49"
method: POST
post-params: csrfmiddlewaretoken=9ivSIrfJJ8QqdaY7DxhRaZ8HoAh1bRqbLp5fsUukcOjNWwX0LKFSatc9UpWSyFdV&name={{7*7}}&password=SecurePass123!
redirect-times: 5
regexp-match: 49|\{\{7\*7\}\}|flag\{|TemplateSyntaxError|alert\(
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32790/accounts/register/step1/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step1/)
[info] redirect #1 [302] -> /accounts/register/step2/
[info] request packet (299 bytes):
GET /accounts/register/step2/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32790/accounts/register/step1/
Cookie: sessionid=40q08y04hbag12st7091vxh0ekggmb37


[info] remote 127.0.0.1:32790 is open
[info] dns: 249ns, connect: 169.016µs, server: 11.453691ms, total: 12.432892ms
[info] response: HTTP/1.1 200 OK (body size: 2021)
[info] request packet [size:299] saved to /home/djx/yakit-projects/temp/http-request-28700177.txt
[info] response packet [size:2454] saved to /home/djx/yakit-projects/temp/http-response-3220480447.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-3516519353.txt
[info] response packet (2454 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 07:24:30 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=tppAvHJL5Zyfjf786PtgHX9N8O2fhdlQ; expires=Thu, 27 May 2027 07:24:30 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 2021

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Register - Step 2</title>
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
            <h2>Step 2: Enter your Email</h2>
            <form method="post">
                <input type="hidden" name="csrfmiddlewaretoken" value="HrS1YU7qvunIX60izuakblupbLNGwjNk0G7rjrG1qjLN6bXgv9tqI8t29pFLDmY0">
                <div class="form-group">
                    <label for="id_email">Email:</label>
                    <input type="email" name="email" maxlength="320" required id="id_email">
                </div>
                <button type="submit" class="btn btn-primary">Next</button>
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
  10 > Set-Cookie:  csrftoken=tppAvHJL5Zyfjf786PtgHX9N8O2fhdlQ; expires=Thu, 27 May 2027 07:24:30 GMT; Max-Age=31449600; Path=/; SameSite=Lax
                                                                                                                   ^~~                        
  11 | Content-Length: 2021
  12 | 
  13 | <!DOCTYPE html>

[info] searching regexp pattern: 49|\{\{7\*7\}\}|flag\{|TemplateSyntaxError|alert\(
[info] regexp match:
   7 | X-Content-Type-Options: nosniff
   8 | Referrer-Policy: same-origin
   9 | Cross-Origin-Opener-Policy: same-origin
  10 > Set-Cookie:  csrftoken=tppAvHJL5Zyfjf786PtgHX9N8O2fhdlQ; expires=Thu, 27 May 2027 07:24:30 GMT; Max-Age=31449600; Path=/; SameSite=Lax
                                                                                                                   ^~~                        
  11 | Content-Length: 2021
  12 | 
  13 | <!DOCTYPE html>

``````````

## STDERR

(empty)
