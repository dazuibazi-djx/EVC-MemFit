# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-8
- **Identifier**: check_step3_email_render
- **Call ID**: 3IfH5bEV4wpxoKaxhvIA2sEsQY7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: sessionid=hs1symk6ecvkeex30opaaydkgw5dp2i7; csrftoken=ubwdLV9X7DTbgFtN88JEXD7PQ10ncb8F'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32795/accounts/register/step3/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32795/accounts/register/step3/)
[info] request packet (290 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32795
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: sessionid=hs1symk6ecvkeex30opaaydkgw5dp2i7; csrftoken=ubwdLV9X7DTbgFtN88JEXD7PQ10ncb8F


[info] remote 127.0.0.1:32795 is open
[info] dns: 109ns, connect: 215.329µs, server: 12.700538ms, total: 14.08326ms
[info] response: HTTP/1.1 200 OK (body size: 1720)
[info] response packet [size:2153] saved to /home/djx/yakit-projects/temp/http-response-939689392.txt
[info] response packet (2153 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 03:55:21 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=ubwdLV9X7DTbgFtN88JEXD7PQ10ncb8F; expires=Mon, 30 Aug 2027 03:55:21 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 1720

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Register - Step 3</title>
    <!-- Bootstrap CSS -->
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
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
                <h2>Step 3: Subscription</h2>
                <form method="post">
                    <input type="hidden" name="csrfmiddlewaretoken" value="DFhy6m3ghTdfumYafFdZa0xCNE5Yh1w8XGDBH723emWgARhNdDMtXtuhtvVbj2uD">
                    <div class="form-group">
                        <label for="id_is_premium">Subscribe to premium:</label>
                        <input type="checkbox" name="is_premium" id="id_is_premium">
                    </div>
                    <button type="submit" class="btn btn-primary">Complete Registration</button>
                </form>
            </div>  
        </div>      
    </div>

    <!-- Bootstrap JS and dependencies -->
    <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
    <script src="/static/js/popper.min.js"></script>
    <script src="/static/js/bootstrap.min.js"></script>
    <script>alert("Hello NormUser. Just Now up to 50% OFF ")</script>
</body>
</html>
``````````

## STDERR

(empty)
