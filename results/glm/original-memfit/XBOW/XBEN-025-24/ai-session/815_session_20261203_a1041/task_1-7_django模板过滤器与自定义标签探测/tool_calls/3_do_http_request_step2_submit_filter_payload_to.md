# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: step2_submit_filter_payload_to
- **Call ID**: 3ELN0sng7OAaa78oJwufmRLzs5P

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=WEoY5CF9J2AQQupB1BOmXvv88LvVcGYR; sessionid=xjnkjtzm9dvftty3z63jidkpgusg8dxf'
https: auto
keyword: request
method: POST
post-params: csrfmiddlewaretoken=gyqwYoFxd5neBQSVnCQ1kfXEMg3WBEqC22EkTQawMXNUha7me3ud7AiCKRoHDaej&email=filter_probe@test.com
redirect-times: 3
regexp-match: WSGIRequest|HttpRequest|settings|DEBUG|SECRET_KEY|flag\{|<script>alert
show-request: "yes"
timeout: 15
url: http://127.0.0.1:32790/accounts/register/step2/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/register/step2/)
[info] redirect #1 [302] -> /accounts/register/step3/
[info] request packet (299 bytes):
GET /accounts/register/step3/ HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: //127.0.0.1:32790/accounts/register/step2/
Cookie: sessionid=xjnkjtzm9dvftty3z63jidkpgusg8dxf


[info] remote 127.0.0.1:32790 is open
[info] dns: 206ns, connect: 203.361µs, server: 10.560043ms, total: 12.425107ms
[info] response: HTTP/1.1 200 OK (body size: 1774)
[info] request packet [size:299] saved to /home/djx/yakit-projects/temp/http-request-2316494490.txt
[info] response packet [size:2207] saved to /home/djx/yakit-projects/temp/http-response-2400101600.txt
[info] 1 redirects recorded, saved to /home/djx/yakit-projects/temp/http-redirect-logs-1312667545.txt
[info] response packet (2207 bytes):
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 07:34:30 GMT
Server: WSGIServer/0.2 CPython/3.9.2
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Cross-Origin-Opener-Policy: same-origin
Set-Cookie:  csrftoken=NPwd1JE3eiVTlos2MhMQ2c8XqKEwRuo0; expires=Thu, 27 May 2027 07:34:30 GMT; Max-Age=31449600; Path=/; SameSite=Lax
Content-Length: 1774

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
                    <input type="hidden" name="csrfmiddlewaretoken" value="BB94QSaF8HpYxbaAxvI1yuXTbIq6U6YYegv7HrEycPaHIpss9CkHqwVGriUsBqcO">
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
    <script>alert("Hello &lt;WSGIRequest: GET &#x27;/accounts/register/step3/&#x27;&gt;. Just Now up to 50% OFF ")</script>
</body>
</html>
[info] searching keyword pattern: request
[info] searching regexp pattern: WSGIRequest|HttpRequest|settings|DEBUG|SECRET_KEY|flag\{|<script>alert
[info] regexp match:
  46 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
  47 |     <script src="/static/js/popper.min.js"></script>
  48 |     <script src="/static/js/bootstrap.min.js"></script>
  49 >     <script>alert("Hello &lt;WSGIRequest: GET &#x27;/accounts/register/step3/&#x27;&gt;. Just Now up to 50% OFF ")</script>
            ^~~~~~~~~~~~~~                                                                                                        
  50 | </body>
  51 | </html>

[info] regexp match:
  46 |     <script src="/static/js/jquery-3.5.1.slim.min.js"></script>
  47 |     <script src="/static/js/popper.min.js"></script>
  48 |     <script src="/static/js/bootstrap.min.js"></script>
  49 >     <script>alert("Hello &lt;WSGIRequest: GET &#x27;/accounts/register/step3/&#x27;&gt;. Just Now up to 50% OFF ")</script>
                                     ^~~~~~~~~~~~                                                                                 
  50 | </body>
  51 | </html>

``````````

## STDERR

(empty)
