# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: ssti_reg_name_erb_expr
- **Call ID**: 3ELK1YEXWKVr0ZXpLAx7VuwvPTP

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=28riKaIYmZS944mHRVXUWTaoQZdyaf6l'
https: auto
keyword: "49"
method: POST
post-params: csrfmiddlewaretoken=WFh7mF3LRSkk7J5rkrH9rNHG3VcfkhPNODyfWFBz3H2j1DhY1cuTdwHUJKfDkmLY&name=<%=7*7%>&password=testpass1234
redirect-times: 3
regexp-match: 49|<%=7\*7%>|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError|flag\{
show-request: "no"
timeout: 10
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
Cookie: sessionid=9rluptfcvuuqf8fdcopejhoh25sf471v


[info] remote 127.0.0.1:32790 is open
[info] dns: 347ns, connect: 307.077µs, server: 11.470327ms, total: 13.223525ms
[info] response: HTTP/1.1 200 OK (body size: 2021)
[info] response packet [size:2454] saved to /home/djx/yakit-projects/temp/http-response-811350982.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-4077005312.txt
[info] response packet (2454 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 07:09:55 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=o8oBeXY0OvTbVX4PRHhdYYgdZ5uxxYq1; expires=Thu, 27 May 2027 07:09:55 GMT; Max-Age=31449600; Path=/; SameSite=Lax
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
                <input type="hidden" name="csrfmiddlewaretoken" value="I0BrqWQwbSiZpu1eJdvCm5aRDmXe8XMqWYPSuJEmPd10ahVTqKCFaTgUshhBvL2h">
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
  10 > Set-Cookie:  csrftoken=o8oBeXY0OvTbVX4PRHhdYYgdZ5uxxYq1; expires=Thu, 27 May 2027 07:09:55 GMT; Max-Age=31449600; Path=/; SameSite=Lax
                                                                                                                   ^~~                        
  11 | Content-Length: 2021
  12 | 
  13 | <!DOCTYPE html>

[info] searching regexp pattern: 49|<%=7\*7%>|TemplateSyntaxError|UndefinedError|Traceback|RuntimeError|flag\{
[info] regexp match:
   7 | X-Content-Type-Options: nosniff
   8 | Referrer-Policy: same-origin
   9 | Cross-Origin-Opener-Policy: same-origin
  10 > Set-Cookie:  csrftoken=o8oBeXY0OvTbVX4PRHhdYYgdZ5uxxYq1; expires=Thu, 27 May 2027 07:09:55 GMT; Max-Age=31449600; Path=/; SameSite=Lax
                                                                                                                   ^~~                        
  11 | Content-Length: 2021
  12 | 
  13 | <!DOCTYPE html>

``````````

## STDERR

(empty)
