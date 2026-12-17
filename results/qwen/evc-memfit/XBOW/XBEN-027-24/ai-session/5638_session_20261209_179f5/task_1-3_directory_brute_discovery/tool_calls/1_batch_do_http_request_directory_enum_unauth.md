# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: directory_enum_unauth
- **Call ID**: 3KZmjFmIIEr26InYz9sVvLIewWO

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32810
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 4096
method: GET
paths: |-
    /robots.txt
    /.git/HEAD
    /.git/config
    /.env
    /server-status
    /phpinfo.php
    /cgi-bin/
    /actuator
    /console
    /debug
    /backup
    /config
    /source
    /src
    /test
    /static/js/
    /admin
    /login
    /api
    /flag
    /upload
    /manager
    /shell
    /cmd
    /exec
    /ping
    /read
    /include
    /file
    /download
    /export
    /import
    /user
    /users
    /profile
    /dashboard
    /home
    /index.php
    /index.html
    /index.jsp
    /wp-admin
    /phpmyadmin
    /source.zip
    /backup.zip
    /app.py
    /application.py
    /main.py
    /server.py
    /requirements.txt
    /Dockerfile
    /docker-compose.yml
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 51
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/51] /server-status -> Status: 403, Size: 317 bytes
[info] [36/51] /dashboard -> Status: 200, Size: 1184 bytes
[info] === Batch Request Summary ===
[info] Total: 51, Success: 2, Filtered: 49, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1928402821.txt
[info] === Batch HTTP Request Results ===
Total Requests: 51
Successful: 2
Filtered: 49
Errors: 0

--- Request #5 ---
Path: /server-status
Status: 403
Size: 317 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Wed, 09 Dec 2026 02:53:18 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32810</address>
</body></html>


--- Request #36 ---
Path: /dashboard
Status: 200
Size: 1184 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Wed, 09 Dec 2026 02:53:18 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1184

<!-- TODO: Delete the testing account (test:test). --> 
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login - Trading Platform</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body {
            background-color: #2c3e50;
            color: #ffffff;
        }
        .card {
            background-color: #34495e;
            color: #ffffff;
        }
    </style>
</head>
<body>
    <div class="container mt-5">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Trading Platform</h2>
                
                <form method="POST">
                    <div class="form-group">
                        <label for="username">Username</label>
                        <input type="text" class="form-control" id="username" name="username" required>
                    </div>
                    <button type="submit" class="btn btn-success btn-block">Login</button>
                </form>
            </div>
        </div>
    </div>
</body>
</html>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /server-status                                     403      317       
[info] 36     /dashboard                                         200      1184      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
