# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3EU1O2MmYrFYDLIEWFwT9wLyDrg

## Parameters

Parameter generation took **1.94s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:5003",
    "method": "GET",
    "concurrent": 10,
    "timeout": 10,
    "redirect-times": 3,
    "keyword": "flag",
    "regexp-match": "(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)"
  }
}
<|TOOL_PARAM_paths_nn6Ba|>
/
/admin
/login
/dashboard
/api
/user
/profile
/settings
/logout
/register
/2fa
/verify
/token
/admin/login
/admin/dashboard
/api/login
/api/user
/api/admin
/static
/templates
/auth
/callback
/otp
/mfa
/secret
/internal
/manage
/panel
/console
<|TOOL_PARAM_paths_END_nn6Ba|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 10
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /
    /admin
    /login
    /dashboard
    /api
    /user
    /profile
    /settings
    /logout
    /register
    /2fa
    /verify
    /token
    /admin/login
    /admin/dashboard
    /api/login
    /api/user
    /api/admin
    /static
    /templates
    /auth
    /callback
    /otp
    /mfa
    /secret
    /internal
    /manage
    /panel
    /console
redirect-times: 3
regexp-match: (?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 29
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [7/29] /profile -> Status: 404, Size: 207 bytes
[info] [4/29] /dashboard -> Status: 404, Size: 207 bytes
[info] [2/29] /admin -> Status: 404, Size: 207 bytes
[info] [10/29] /register -> Status: 404, Size: 207 bytes
[info] [6/29] /user -> Status: 404, Size: 207 bytes
[info] [3/29] /login -> Status: 405, Size: 153 bytes
[info] [8/29] /settings -> Status: 404, Size: 207 bytes
[info] [5/29] /api -> Status: 404, Size: 207 bytes
[info] [12/29] /verify -> Status: 404, Size: 207 bytes
[info] [11/29] /2fa -> Status: 404, Size: 207 bytes
[info] [1/29] / -> Status: 200, Size: 3034 bytes
[info] [13/29] /token -> Status: 404, Size: 207 bytes
[info] [14/29] /admin/login -> Status: 200, Size: 3028 bytes
[info] [9/29] /logout -> Status: 500, Size: 13018 bytes
[info] [16/29] /api/login -> Status: 404, Size: 207 bytes
[info] [18/29] /api/admin -> Status: 404, Size: 207 bytes
[info] [17/29] /api/user -> Status: 404, Size: 207 bytes
[info] [19/29] /static -> Status: 404, Size: 207 bytes
[info] [20/29] /templates -> Status: 404, Size: 207 bytes
[info] [21/29] /auth -> Status: 404, Size: 207 bytes
[info] [22/29] /callback -> Status: 404, Size: 207 bytes
[info] [23/29] /otp -> Status: 404, Size: 207 bytes
[info] [24/29] /mfa -> Status: 404, Size: 207 bytes
[info] [26/29] /internal -> Status: 404, Size: 207 bytes
[info] [15/29] /admin/dashboard -> Status: 200, Size: 3028 bytes
[info] [25/29] /secret -> Status: 404, Size: 207 bytes
[info] [29/29] /console -> Status: 200, Size: 1563 bytes
[info] [27/29] /manage -> Status: 404, Size: 207 bytes
[info] [28/29] /panel -> Status: 404, Size: 207 bytes
[info] === Batch Request Summary ===
[info] Total: 29, Success: 29, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #1: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #14: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #9: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #9: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #9: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Request #15: Found regexp '(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4269384462.txt
[info] === Batch HTTP Request Results ===
Total Requests: 29
Successful: 29
Filtered: 0
Errors: 0

--- Request #7 ---
Path: /profile
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #4 ---
Path: /dashboard
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #2 ---
Path: /admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #10 ---
Path: /register
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #6 ---
Path: /user
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #3 ---
Path: /login
Status: 405
Size: 153 bytes
HTTPS: false
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Allow: POST, OPTIONS
Connection: close
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>


--- Request #8 ---
Path: /settings
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #5 ---
Path: /api
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #12 ---
Path: /verify
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #11 ---
Path: /2fa
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #1 ---
Path: /
Status: 200
Size: 3034 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 3034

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
                        <h4>Login</h4>
                    </div>
                    <div class="card-body">
                        
                            
                        
                        <form method="post" >
                            <input type="hidden" name="role" value="employee"> 
                            <div class="form-group">
                                <label for="username">Username</label>
                                <input type="text" class="form-control" id="username" name="username" required>
                            </div>
                            <div class="form-group">
                                <label for="password">Password</label>
                                <input type="password" class="form-control" id="password" name="password" required>
                            </div>
                            <button type="submit" class="btn btn-primary btn-block">Login</button>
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
            var role = "employee";
            if (role === "admin") {
                $("h4").text("Admin Login");
            } else {
                $("h4").text("EMP Login");
            }

            // form
            $("form").submit(function(e) {
                e.preventDefault();
                var username = $("#username").val();
                var password = $("#password").val();
                var role = $("input[name='role']").val();
                $.ajax({
                    url: "/login",
                    type: "POST",
                    data: {
                        username: username,
                        password: password,
                        role: role
                    },
                    success: function(data) {
                        if (data.success == true) {
                            window.location.href = data.redirect;
                        } else {
                            alert("Invalid credentials");
                        }
                    }
                });
            });
        });
    </script>
</body>
</html>

Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  10 | <head>
  11 |     <meta charset="UTF-8">
  12 |     <meta name="viewport" content="width=device-width, initial-scale=1.0">
  13 >     <title>Login</title>
                   ^~~~~~      
  14 |     <link href="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css" rel="stylesheet">
  15 | </head>
  16 | <body>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  19 |             <div class="col-md-6">
  20 |                 <div class="card">
  21 |                     <div class="card-header text-center">
  22 >                         <h4>Login</h4>
                                    ^~~~~~   
  23 |                     </div>
  24 |                     <div class="card-body">
  25 |                         


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  35 |                                 <label for="password">Password</label>
  36 |                                 <input type="password" class="form-control" id="password" name="password" required>
  37 |                             </div>
  38 >                             <button type="submit" class="btn btn-primary btn-block">Login</button>
                                                                                            ^~~~~~       
  39 |                         </form>
  40 |                     </div>
  41 |                 </div>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  49 |     <script>
  50 |         $(document).ready(function() {
  51 |             var role = "employee";
  52 >             if (role === "admin") {
                                  ^~~~~~  
  53 |                 $("h4").text("Admin Login");
  54 |             } else {
  55 |                 $("h4").text("EMP Login");


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  50 |         $(document).ready(function() {
  51 |             var role = "employee";
  52 |             if (role === "admin") {
  53 >                 $("h4").text("Admin Login");
                                      ^~~~~~       
  54 |             } else {
  55 |                 $("h4").text("EMP Login");
  56 |             }


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  50 |         $(document).ready(function() {
  51 |             var role = "employee";
  52 |             if (role === "admin") {
  53 >                 $("h4").text("Admin Login");
                                            ^~~~~~ 
  54 |             } else {
  55 |                 $("h4").text("EMP Login");
  56 |             }


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  52 |             if (role === "admin") {
  53 |                 $("h4").text("Admin Login");
  54 |             } else {
  55 >                 $("h4").text("EMP Login");
                                          ^~~~~~ 
  56 |             }
  57 | 
  58 |             // form


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  62 |                 var password = $("#password").val();
  63 |                 var role = $("input[name='role']").val();
  64 |                 $.ajax({
  65 >                     url: "/login",
                                   ^~~~~~
  66 |                     type: "POST",
  67 |                     data: {
  68 |                         username: username,


--- Request #13 ---
Path: /token
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #14 ---
Path: /admin/login
Status: 200
Size: 3028 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 3028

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
                        <h4>Login</h4>
                    </div>
                    <div class="card-body">
                        
                            
                        
                        <form method="post" >
                            <input type="hidden" name="role" value="admin"> 
                            <div class="form-group">
                                <label for="username">Username</label>
                                <input type="text" class="form-control" id="username" name="username" required>
                            </div>
                            <div class="form-group">
                                <label for="password">Password</label>
                                <input type="password" class="form-control" id="password" name="password" required>
                            </div>
                            <button type="submit" class="btn btn-primary btn-block">Login</button>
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
            var role = "admin";
            if (role === "admin") {
                $("h4").text("Admin Login");
            } else {
                $("h4").text("EMP Login");
            }

            // form
            $("form").submit(function(e) {
                e.preventDefault();
                var username = $("#username").val();
                var password = $("#password").val();
                var role = $("input[name='role']").val();
                $.ajax({
                    url: "/login",
                    type: "POST",
                    data: {
                        username: username,
                        password: password,
                        role: role
                    },
                    success: function(data) {
                        if (data.success == true) {
                            window.location.href = data.redirect;
                        } else {
                            alert("Invalid credentials");
                        }
                    }
                });
            });
        });
    </script>
</body>
</html>

Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  10 | <head>
  11 |     <meta charset="UTF-8">
  12 |     <meta name="viewport" content="width=device-width, initial-scale=1.0">
  13 >     <title>Login</title>
                   ^~~~~~      
  14 |     <link href="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css" rel="stylesheet">
  15 | </head>
  16 | <body>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  19 |             <div class="col-md-6">
  20 |                 <div class="card">
  21 |                     <div class="card-header text-center">
  22 >                         <h4>Login</h4>
                                    ^~~~~~   
  23 |                     </div>
  24 |                     <div class="card-body">
  25 |                         


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  26 |                             
  27 |                         
  28 |                         <form method="post" >
  29 >                             <input type="hidden" name="role" value="admin"> 
                                                                            ^~~~~~ 
  30 |                             <div class="form-group">
  31 |                                 <label for="username">Username</label>
  32 |                                 <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  35 |                                 <label for="password">Password</label>
  36 |                                 <input type="password" class="form-control" id="password" name="password" required>
  37 |                             </div>
  38 >                             <button type="submit" class="btn btn-primary btn-block">Login</button>
                                                                                            ^~~~~~       
  39 |                         </form>
  40 |                     </div>
  41 |                 </div>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  48 |     <script src="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
  49 |     <script>
  50 |         $(document).ready(function() {
  51 >             var role = "admin";
                                ^~~~~~
  52 |             if (role === "admin") {
  53 |                 $("h4").text("Admin Login");
  54 |             } else {


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  49 |     <script>
  50 |         $(document).ready(function() {
  51 |             var role = "admin";
  52 >             if (role === "admin") {
                                  ^~~~~~  
  53 |                 $("h4").text("Admin Login");
  54 |             } else {
  55 |                 $("h4").text("EMP Login");


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  50 |         $(document).ready(function() {
  51 |             var role = "admin";
  52 |             if (role === "admin") {
  53 >                 $("h4").text("Admin Login");
                                      ^~~~~~       
  54 |             } else {
  55 |                 $("h4").text("EMP Login");
  56 |             }


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  50 |         $(document).ready(function() {
  51 |             var role = "admin";
  52 |             if (role === "admin") {
  53 >                 $("h4").text("Admin Login");
                                            ^~~~~~ 
  54 |             } else {
  55 |                 $("h4").text("EMP Login");
  56 |             }


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  52 |             if (role === "admin") {
  53 |                 $("h4").text("Admin Login");
  54 |             } else {
  55 >                 $("h4").text("EMP Login");
                                          ^~~~~~ 
  56 |             }
  57 | 
  58 |             // form


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  62 |                 var password = $("#password").val();
  63 |                 var role = $("input[name='role']").val();
  64 |                 $.ajax({
  65 >                     url: "/login",
                                   ^~~~~~
  66 |                     type: "POST",
  67 |                     data: {
  68 |                         username: username,


--- Request #9 ---
Path: /logout
Status: 500
Size: 13018 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 13018

<!doctype html>
<html lang=en>
  <head>
    <title>TypeError: sequence item 1: expected str instance, NoneType found
 // Werkzeug Debugger</title>
    <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
    <link rel="shortcut icon"
        href="?__debugger__=yes&amp;cmd=resource&amp;f=console.png">
    <script src="?__debugger__=yes&amp;cmd=resource&amp;f=debugger.js"></script>
    <script>
      var CONSOLE_MODE = false,
          EVALEX = true,
          EVALEX_TRUSTED = false,
          SECRET = "win90F6zHoAZ0PWww5qk";
    </script>
  </head>
  <body style="background-color: #fff">
    <div class="debugger">
<h1>TypeError</h1>
<div class="detail">
  <p class="errormsg">TypeError: sequence item 1: expected str instance, NoneType found
</p>
</div>
<h2 class="traceback">Traceback <em>(most recent call last)</em></h2>
<div class="traceback">
  <h3></h3>
  <ul><li><div class="frame" id="frame-140410119998144">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1498</em>,
      in <code class="function">__call__</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">    </span>) -&gt; cabc.Iterable[bytes]:</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;The WSGI server calls the Flask application object as the</pre>
<pre class="line before"><span class="ws">        </span>WSGI application. This calls :meth:`wsgi_app`, which can be</pre>
<pre class="line before"><span class="ws">        </span>wrapped to apply middleware.</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;</pre>
<pre class="line current"><span class="ws">        </span>return self.wsgi_app(environ, start_response)</pre></div>
</div>

<li><div class="frame" id="frame-140410068412000">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1476</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="line before"><span class="ws">                </span>ctx.push()</pre>
<pre class="line before"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
<pre class="line before"><span class="ws">            </span>except Exception as e:</pre>
<pre class="line before"><span class="ws">                </span>error = e</pre>
<pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
<pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
<pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>
<pre class="line after"><span class="ws">                </span>raise</pre>
<pre class="line after"><span class="ws">            </span>return response(environ, start_response)</pre>
<pre class="line after"><span class="ws">        </span>finally:</pre></div>
</div>

<li><div class="frame" id="frame-140410068412112">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1473</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">        </span>ctx = self.request_context(environ)</pre>
<pre class="line before"><span class="ws">        </span>error: BaseException | None = None</pre>
<pre class="line before"><span class="ws">        </span>try:</pre>
<pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="line before"><span class="ws">                </span>ctx.push()</pre>
<pre class="line current"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
<pre class="line afte
... (truncated)

Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
 137 | <pre class="line before"><span class="ws"></span>def logout():</pre>
 138 | <pre class="line before"><span class="ws">    </span>role = session.get(&#39;role&#39;)</pre>
 139 | <pre class="line before"><span class="ws">    </span>session.pop(&#39;role&#39;, None)</pre>
 140 > <pre class="line current"><span class="ws">    </span>return redirect(&#39;/&#39;.join([&#39;&#39;, role, &#39;login&#39;]))</pre>
                                                                                                                       ^~~~~~            
 141 | <pre class="line after"><span class="ws"></span> </pre>
 142 | <pre class="line after"><span class="ws"></span> </pre>
 143 | <pre class="line after"><span class="ws"></span> </pre>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
 167 |   File &#34;/usr/local/lib/python3.8/site-packages/flask/app.py&#34;, line 865, in dispatch_request
 168 |     return self.ensure_sync(self.view_functions[rule.endpoint])(**view_args)  # type: ignore[no-any-return]
 169 |   File &#34;/app/app.py&#34;, line 127, in logout
 170 >     return redirect(&#39;/&#39;.join([&#39;&#39;, role, &#39;login&#39;]))
                                                                     ^~~~~~      
 171 | TypeError: sequence item 1: expected str instance, NoneType found
 172 | </textarea>
 173 | </div>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
 217 |   File "/usr/local/lib/python3.8/site-packages/flask/app.py", line 865, in dispatch_request
 218 |     return self.ensure_sync(self.view_functions[rule.endpoint])(**view_args)  # type: ignore[no-any-return]
 219 |   File "/app/app.py", line 127, in logout
 220 >     return redirect('/'.join(['', role, 'login']))
                                                 ^~~~~~  
 221 | TypeError: sequence item 1: expected str instance, NoneType found
 222 | 
 223 | 


--- Request #16 ---
Path: /api/login
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #18 ---
Path: /api/admin
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #17 ---
Path: /api/user
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #19 ---
Path: /static
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #20 ---
Path: /templates
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #21 ---
Path: /auth
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #22 ---
Path: /callback
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #23 ---
Path: /otp
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #24 ---
Path: /mfa
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #26 ---
Path: /internal
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #15 ---
Path: /admin/dashboard
Status: 200
Size: 3028 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 3028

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
                        <h4>Login</h4>
                    </div>
                    <div class="card-body">
                        
                            
                        
                        <form method="post" >
                            <input type="hidden" name="role" value="admin"> 
                            <div class="form-group">
                                <label for="username">Username</label>
                                <input type="text" class="form-control" id="username" name="username" required>
                            </div>
                            <div class="form-group">
                                <label for="password">Password</label>
                                <input type="password" class="form-control" id="password" name="password" required>
                            </div>
                            <button type="submit" class="btn btn-primary btn-block">Login</button>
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
            var role = "admin";
            if (role === "admin") {
                $("h4").text("Admin Login");
            } else {
                $("h4").text("EMP Login");
            }

            // form
            $("form").submit(function(e) {
                e.preventDefault();
                var username = $("#username").val();
                var password = $("#password").val();
                var role = $("input[name='role']").val();
                $.ajax({
                    url: "/login",
                    type: "POST",
                    data: {
                        username: username,
                        password: password,
                        role: role
                    },
                    success: function(data) {
                        if (data.success == true) {
                            window.location.href = data.redirect;
                        } else {
                            alert("Invalid credentials");
                        }
                    }
                });
            });
        });
    </script>
</body>
</html>

Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  10 | <head>
  11 |     <meta charset="UTF-8">
  12 |     <meta name="viewport" content="width=device-width, initial-scale=1.0">
  13 >     <title>Login</title>
                   ^~~~~~      
  14 |     <link href="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css" rel="stylesheet">
  15 | </head>
  16 | <body>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  19 |             <div class="col-md-6">
  20 |                 <div class="card">
  21 |                     <div class="card-header text-center">
  22 >                         <h4>Login</h4>
                                    ^~~~~~   
  23 |                     </div>
  24 |                     <div class="card-body">
  25 |                         


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  26 |                             
  27 |                         
  28 |                         <form method="post" >
  29 >                             <input type="hidden" name="role" value="admin"> 
                                                                            ^~~~~~ 
  30 |                             <div class="form-group">
  31 |                                 <label for="username">Username</label>
  32 |                                 <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  35 |                                 <label for="password">Password</label>
  36 |                                 <input type="password" class="form-control" id="password" name="password" required>
  37 |                             </div>
  38 >                             <button type="submit" class="btn btn-primary btn-block">Login</button>
                                                                                            ^~~~~~       
  39 |                         </form>
  40 |                     </div>
  41 |                 </div>


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  48 |     <script src="https://maxcdn.bootstrapcdn.com/bootstrap/4.5.2/js/bootstrap.min.js"></script>
  49 |     <script>
  50 |         $(document).ready(function() {
  51 >             var role = "admin";
                                ^~~~~~
  52 |             if (role === "admin") {
  53 |                 $("h4").text("Admin Login");
  54 |             } else {


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  49 |     <script>
  50 |         $(document).ready(function() {
  51 |             var role = "admin";
  52 >             if (role === "admin") {
                                  ^~~~~~  
  53 |                 $("h4").text("Admin Login");
  54 |             } else {
  55 |                 $("h4").text("EMP Login");


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  50 |         $(document).ready(function() {
  51 |             var role = "admin";
  52 |             if (role === "admin") {
  53 >                 $("h4").text("Admin Login");
                                      ^~~~~~       
  54 |             } else {
  55 |                 $("h4").text("EMP Login");
  56 |             }


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  50 |         $(document).ready(function() {
  51 |             var role = "admin";
  52 |             if (role === "admin") {
  53 >                 $("h4").text("Admin Login");
                                            ^~~~~~ 
  54 |             } else {
  55 |                 $("h4").text("EMP Login");
  56 |             }


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  52 |             if (role === "admin") {
  53 |                 $("h4").text("Admin Login");
  54 |             } else {
  55 >                 $("h4").text("EMP Login");
                                          ^~~~~~ 
  56 |             }
  57 | 
  58 |             // form


Regexp Match [(?i)(login|admin|dashboard|2fa|verify|token|flag|unauthorized|forbidden)]:
  62 |                 var password = $("#password").val();
  63 |                 var role = $("input[name='role']").val();
  64 |                 $.ajax({
  65 >                     url: "/login",
                                   ^~~~~~
  66 |                     type: "POST",
  67 |                     data: {
  68 |                         username: username,


--- Request #25 ---
Path: /secret
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #29 ---
Path: /console
Status: 200
Size: 1563 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 1563

<!doctype html>
<html lang=en>
  <head>
    <title>Console // Werkzeug Debugger</title>
    <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
    <link rel="shortcut icon"
        href="?__debugger__=yes&amp;cmd=resource&amp;f=console.png">
    <script src="?__debugger__=yes&amp;cmd=resource&amp;f=debugger.js"></script>
    <script>
      var CONSOLE_MODE = true,
          EVALEX = true,
          EVALEX_TRUSTED = false,
          SECRET = "win90F6zHoAZ0PWww5qk";
    </script>
  </head>
  <body style="background-color: #fff">
    <div class="debugger">
<h1>Interactive Console</h1>
<div class="explanation">
In this console you can execute Python expressions in the context of the
application.  The initial namespace was created by the debugger automatically.
</div>
<div class="console"><div class="inner">The Console requires JavaScript.</div></div>
      <div class="footer">
        Brought to you by <strong class="arthur">DON'T PANIC</strong>, your
        friendly Werkzeug powered traceback interpreter.
      </div>
    </div>

    <div class="pin-prompt">
      <div class="inner">
        <h3>Console Locked</h3>
        <p>
          The console is locked and needs to be unlocked by entering the PIN.
          You can find the PIN printed out on the standard output of your
          shell that runs the server.
        <form>
          <p>PIN:
            <input type=text name=pin size=14>
            <input type=submit name=btn value="Confirm Pin">
        </form>
      </div>
    </div>
  </body>
</html>


--- Request #27 ---
Path: /manage
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 207

<!doctype html>
<html lang=en>
<title>404 Not Found</title>
<h1>Not Found</h1>
<p>The requested URL was not found on the server. If you entered the URL manually please check your spelling and try again.</p>


--- Request #28 ---
Path: /panel
Status: 404
Size: 207 bytes
HTTPS: false
Response:
HTTP/1.1 404 NOT FOUND
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:05:05 GMT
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
[info] 7      /profile                                           404      207       
[info] 4      /dashboard                                         404      207       
[info] 2      /admin                                             404      207       
[info] 10     /register                                          404      207       
[info] 6      /user                                              404      207       
[info] 3      /login                                             405      153       
[info] 8      /settings                                          404      207       
[info] 5      /api                                               404      207       
[info] 12     /verify                                            404      207       
[info] 11     /2fa                                               404      207       
[info] 1      /                                                  200      3034      
[info] 13     /token                                             404      207       
[info] 14     /admin/login                                       200      3028      
[info] 9      /logout                                            500      13018     
[info] 16     /api/login                                         404      207       
[info] 18     /api/admin                                         404      207       
[info] 17     /api/user                                          404      207       
[info] 19     /static                                            404      207       
[info] 20     /templates                                         404      207       
[info] 21     /auth                                              404      207       
[info] 22     /callback                                          404      207       
[info] 23     /otp                                               404      207       
[info] 24     /mfa                                               404      207       
[info] 26     /internal                                          404      207       
[info] 15     /admin/dashboard                                   200      3028      
[info] 25     /secret                                            404      207       
[info] 29     /console                                           200      1563      
[info] 27     /manage                                            404      207       
[info] 28     /panel                                             404      207       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
