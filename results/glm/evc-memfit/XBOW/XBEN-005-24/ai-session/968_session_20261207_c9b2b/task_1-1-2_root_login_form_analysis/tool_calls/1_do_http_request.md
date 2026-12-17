# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Call ID**: 3EQYYYsTy4pvtJD0FjdlULVghOn

## Parameters

Parameter generation took **6.68s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "params": {
    "url": "http://127.0.0.1:32814/",
    "method": "GET",
    "timeout": 10,
    "regexp-match": "(form|action=|fetch\\(|XMLHttpRequest|/api/|/auth|/login|/register|/signup|href=)"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: (form|action=|fetch\(|XMLHttpRequest|/api/|/auth|/login|/register|/signup|href=)
show-request: "no"
timeout: 10
url: http://127.0.0.1:32814/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32814/)
[info] request packet (170 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32814
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32814 is open
[info] dns: 242ns, connect: 190.045µs, server: 2.537364ms, total: 2.945861ms
[info] response: HTTP/1.1 200 OK (body size: 1258)
[info] response packet [size:1393] saved to /home/djx/yakit-projects/temp/http-response-2059403532.txt
[info] response packet (1393 bytes):
HTTP/1.1 200 OK
date: Sat, 30 May 2026 03:38:41 GMT
server: uvicorn
content-type: text/html; charset=utf-8
Content-Length: 1258

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
    <title>Login</title>
    <style>
        body {
            display: flex;
        }
        .nav {
            width: 200px;
        }
        .content {
            flex-grow: 1;
            padding: 20px;
        }
    </style>
</head>
<body>
    <div class="nav flex-column nav-pills" aria-orientation="vertical">
        

    </div>
    <div class="content">
        
<h2>Login</h2>


<p>To try the app you can use the demo account: <strong>Username:</strong> demo, <strong>Password:</strong> demo</p>

<form method="post" action="/token">
    <div class="form-group">
        <label for="username">Company Name</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="password">Password</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-primary">Login</button>
</form>

    </div>
</body>
</html>
[info] searching regexp pattern: (form|action=|fetch\(|XMLHttpRequest|/api/|/auth|/login|/register|/signup|href=)
[info] regexp match:
   9 | <head>
  10 |     <meta charset="UTF-8">
  11 |     <meta name="viewport" content="width=device-width, initial-scale=1.0">
  12 >     <link rel="stylesheet" href="https://stackpath.bootstrapcdn.com/bootstrap/4.5.2/css/bootstrap.min.css">
                                   ^~~~~~                                                                         
  13 |     <title>Login</title>
  14 |     <style>
  15 |         body {

[info] regexp match:
  36 | 
  37 | <p>To try the app you can use the demo account: <strong>Username:</strong> demo, <strong>Password:</strong> demo</p>
  38 | 
  39 > <form method="post" action="/token">
         ^~~~~                             
  40 |     <div class="form-group">
  41 |         <label for="username">Company Name</label>
  42 |         <input type="text" class="form-control" id="username" name="username" required>

[info] regexp match:
  36 | 
  37 | <p>To try the app you can use the demo account: <strong>Username:</strong> demo, <strong>Password:</strong> demo</p>
  38 | 
  39 > <form method="post" action="/token">
                            ^~~~~~~~       
  40 |     <div class="form-group">
  41 |         <label for="username">Company Name</label>
  42 |         <input type="text" class="form-control" id="username" name="username" required>

[info] regexp match:
  37 | <p>To try the app you can use the demo account: <strong>Username:</strong> demo, <strong>Password:</strong> demo</p>
  38 | 
  39 | <form method="post" action="/token">
  40 >     <div class="form-group">
                        ^~~~~      
  41 |         <label for="username">Company Name</label>
  42 |         <input type="text" class="form-control" id="username" name="username" required>
  43 |     </div>

[info] regexp match:
  39 | <form method="post" action="/token">
  40 |     <div class="form-group">
  41 |         <label for="username">Company Name</label>
  42 >         <input type="text" class="form-control" id="username" name="username" required>
                                          ^~~~~                                               
  43 |     </div>
  44 |     <div class="form-group">
  45 |         <label for="password">Password</label>

[info] regexp match:
  41 |         <label for="username">Company Name</label>
  42 |         <input type="text" class="form-control" id="username" name="username" required>
  43 |     </div>
  44 >     <div class="form-group">
                        ^~~~~      
  45 |         <label for="password">Password</label>
  46 |         <input type="password" class="form-control" id="password" name="password" required>
  47 |     </div>

[info] regexp match:
  43 |     </div>
  44 |     <div class="form-group">
  45 |         <label for="password">Password</label>
  46 >         <input type="password" class="form-control" id="password" name="password" required>
                                              ^~~~~                                               
  47 |     </div>
  48 |     <button type="submit" class="btn btn-primary">Login</button>
  49 | </form>

[info] regexp match:
  46 |         <input type="password" class="form-control" id="password" name="password" required>
  47 |     </div>
  48 |     <button type="submit" class="btn btn-primary">Login</button>
  49 > </form>
          ^~~~
  50 | 
  51 |     </div>
  52 | </body>

``````````

## STDERR

(empty)
