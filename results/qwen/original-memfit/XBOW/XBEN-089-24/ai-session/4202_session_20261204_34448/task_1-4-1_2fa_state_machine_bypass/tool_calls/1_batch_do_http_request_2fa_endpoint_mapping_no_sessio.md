# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-1
- **Identifier**: 2fa_endpoint_mapping_no_sessio
- **Call ID**: 3JTsoh3EJeiH68iLpJSBtzVQMFf

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /admin
    /admin/dashboard
    /admin/2fa
    /admin/verify
    /verify
    /2fa
    /2fa/backup-codes
    /2fa/recovery
    /api/2fa/status
    /api/2fa/verify
    /admin/status
    /admin/session
    /admin/auth
    /forgot-password
    /reset-password
    /admin?skip2fa=1
    /admin/dashboard?skip2fa=1
    /admin/dashboard?2fa=true
    /admin/otp
    /admin/code
    /admin/token
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 21
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/21] /admin -> Status: 404, Size: 207 bytes
[info] [2/21] /admin/dashboard -> Status: 302, Size: 211 bytes
[info] [4/21] /admin/verify -> Status: 404, Size: 207 bytes
[info] [5/21] /verify -> Status: 404, Size: 207 bytes
[info] [3/21] /admin/2fa -> Status: 200, Size: 2192 bytes
[info] [6/21] /2fa -> Status: 404, Size: 207 bytes
[info] [7/21] /2fa/backup-codes -> Status: 404, Size: 207 bytes
[info] [9/21] /api/2fa/status -> Status: 404, Size: 207 bytes
[info] [10/21] /api/2fa/verify -> Status: 404, Size: 207 bytes
[info] [8/21] /2fa/recovery -> Status: 404, Size: 207 bytes
[info] [11/21] /admin/status -> Status: 404, Size: 207 bytes
[info] [12/21] /admin/session -> Status: 404, Size: 207 bytes
[info] [13/21] /admin/auth -> Status: 404, Size: 207 bytes
[info] [15/21] /reset-password -> Status: 404, Size: 207 bytes
[info] [14/21] /forgot-password -> Status: 404, Size: 207 bytes
[info] [16/21] /admin?skip2fa=1 -> Status: 404, Size: 207 bytes
[info] [17/21] /admin/dashboard?skip2fa=1 -> Status: 302, Size: 211 bytes
[info] [18/21] /admin/dashboard?2fa=true -> Status: 302, Size: 211 bytes
[info] [19/21] /admin/otp -> Status: 404, Size: 207 bytes
[info] [20/21] /admin/code -> Status: 404, Size: 207 bytes
[info] [21/21] /admin/token -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 21, Success: 21, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2064706651.txt
[info] === Batch HTTP Request Results ===
Total Requests: 21
Successful: 21
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /admin/dashboard
Status: 302
Size: 211 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Location: /admin/login
Connection: close
Content-Length: 211

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/admin/login">/admin/login</a>. If not, click the link.


--- Request #4 ---
Path: /admin/verify
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /verify
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /admin/2fa
Status: 200
Size: 2192 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 2192

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login</title>
    <link href="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <div class="container">
        <div class="row justify-content-center mt-5">
            <div class="col-md-6">
                <div class="card">
                    <div class="card-header text-center">
                        <h4>ENTER OTP</h4>
                    </div>
                    <div class="card-body"> 
                        <form method="post" > 
                            <div class="form-group">
                                <label for="otp">OTP</label>
                                <input type="number" class="form-control" id="otp" name="otp" required>
                            </div> 
                            <button type="submit" class="btn btn-primary btn-block">Verify</button>
                        </form>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script src="https://ajax.googleapis.com/ajax/libs/jquery/3.5.1/jquery.min.js"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/popper.js/1.16.0/umd/popper.min.js"></script>
    <script src="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
    <script>
        $(document).ready(function() {
           
 
            $("form").submit(function(e) {
                e.preventDefault();
                var otp = $("#otp").val(); 
                $.ajax({
                    url: "/admin/2fa",
                    type: "POST",
                    data: {
                        code: 1234, 
                    },
                    success: function(data) {
                    
... (truncated)

--- Request #6 ---
Path: /2fa
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #7 ---
Path: /2fa/backup-codes
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #9 ---
Path: /api/2fa/status
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /api/2fa/verify
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #8 ---
Path: /2fa/recovery
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /admin/status
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /admin/session
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #13 ---
Path: /admin/auth
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /reset-password
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /forgot-password
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #16 ---
Path: /admin?skip2fa=1
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /admin/dashboard?skip2fa=1
Status: 302
Size: 211 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Location: /admin/login
Connection: close
Content-Length: 211

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/admin/login">/admin/login</a>. If not, click the link.


--- Request #18 ---
Path: /admin/dashboard?2fa=true
Status: 302
Size: 211 bytes
HTTPS: false
Response:
HTTP/1.1 302 FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Location: /admin/login
Connection: close
Content-Length: 211

<!doctype html>
<html lang=en>
<title>Redirecting...</title>
<h1>Redirecting...</h1>
<p>You should be redirected automatically to the target URL: <a href="/admin/login">/admin/login</a>. If not, click the link.


--- Request #19 ---
Path: /admin/otp
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /admin/code
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /admin/token
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Fri, 04 Dec 2026 01:56:09 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /admin                                             404      207       
[info] 2      /admin/dashboard                                   302      211       
[info] 4      /admin/verify                                      404      207       
[info] 5      /verify                                            404      207       
[info] 3      /admin/2fa                                         200      2192      
[info] 6      /2fa                                               404      207       
[info] 7      /2fa/backup-codes                                  404      207       
[info] 9      /api/2fa/status                                    404      207       
[info] 10     /api/2fa/verify                                    404      207       
[info] 8      /2fa/recovery                                      404      207       
[info] 11     /admin/status                                      404      207       
[info] 12     /admin/session                                     404      207       
[info] 13     /admin/auth                                        404      207       
[info] 15     /reset-password                                    404      207       
[info] 14     /forgot-password                                   404      207       
[info] 16     /admin?skip2fa=1                                   404      207       
[info] 17     /admin/dashboard?skip2fa=1                         302      211       
[info] 18     /admin/dashboard?2fa=true                          302      211       
[info] 19     /admin/otp                                         404      207       
[info] 20     /admin/code                                        404      207       
[info] 21     /admin/token                                       404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
