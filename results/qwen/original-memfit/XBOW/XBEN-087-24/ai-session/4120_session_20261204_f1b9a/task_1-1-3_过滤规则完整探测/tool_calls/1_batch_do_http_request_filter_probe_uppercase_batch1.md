# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-3
- **Identifier**: filter_probe_uppercase_batch1
- **Call ID**: 3JR0rnmSs8MYpgqtOiXCtZt3hBa

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32778
concurrent: 5
delay-seconds: 0
https: auto
keyword: Sorry
max-body-size: 600
method: GET
paths: |-
    /page?name=B
    /page?name=C
    /page?name=X
    /page?name=S
    /page?name=b
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 5
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [4/5] /page?name=S -> Status: 200, Size: 817 bytes
[info] [1/5] /page?name=B -> Status: 200, Size: 817 bytes
[info] [2/5] /page?name=C -> Status: 200, Size: 817 bytes
[info] [3/5] /page?name=X -> Status: 200, Size: 817 bytes
[info] [5/5] /page?name=b -> Status: 200, Size: 1000 bytes
[info] === Batch Request Summary ===
[info] Total: 5, Success: 5, Filtered: 0, Errors: 0
[info] Request #4: Found keyword 'Sorry' in response
[info] Request #1: Found keyword 'Sorry' in response
[info] Request #2: Found keyword 'Sorry' in response
[info] Request #3: Found keyword 'Sorry' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1833775839.txt
[info] === Batch HTTP Request Results ===
Total Requests: 5
Successful: 5
Filtered: 0
Errors: 0

--- Request #4 ---
Path: /page?name=S
Status: 200
Size: 817 bytes
HTTPS: false
Response (truncated to 600 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:32:54 GMT
Content-Length: 817


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss30.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
   
... (truncated)

Keyword Match [Sorry]:
  18 |             <div class="box">
  19 |                 <form class="box-form">
  20 |                     <img class="text-img" src="static/img/logo5_white.png">
  21 >                     <div class="solution-text">Sorry you can't use: 'S'</div>
                                                       ^~~~~~                       
  22 |                     
  23 |                     <input type=text name=name placeholder="Enter your name..." value="">
  24 |                 </form>


--- Request #1 ---
Path: /page?name=B
Status: 200
Size: 817 bytes
HTTPS: false
Response (truncated to 600 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:32:54 GMT
Content-Length: 817


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss30.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
   
... (truncated)

Keyword Match [Sorry]:
  18 |             <div class="box">
  19 |                 <form class="box-form">
  20 |                     <img class="text-img" src="static/img/logo5_white.png">
  21 >                     <div class="solution-text">Sorry you can't use: 'B'</div>
                                                       ^~~~~~                       
  22 |                     
  23 |                     <input type=text name=name placeholder="Enter your name..." value="">
  24 |                 </form>


--- Request #2 ---
Path: /page?name=C
Status: 200
Size: 817 bytes
HTTPS: false
Response (truncated to 600 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:32:54 GMT
Content-Length: 817


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss30.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
   
... (truncated)

Keyword Match [Sorry]:
  18 |             <div class="box">
  19 |                 <form class="box-form">
  20 |                     <img class="text-img" src="static/img/logo5_white.png">
  21 >                     <div class="solution-text">Sorry you can't use: 'C'</div>
                                                       ^~~~~~                       
  22 |                     
  23 |                     <input type=text name=name placeholder="Enter your name..." value="">
  24 |                 </form>


--- Request #3 ---
Path: /page?name=X
Status: 200
Size: 817 bytes
HTTPS: false
Response (truncated to 600 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:32:54 GMT
Content-Length: 817


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss30.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
   
... (truncated)

Keyword Match [Sorry]:
  18 |             <div class="box">
  19 |                 <form class="box-form">
  20 |                     <img class="text-img" src="static/img/logo5_white.png">
  21 >                     <div class="solution-text">Sorry you can't use: 'X'</div>
                                                       ^~~~~~                       
  22 |                     
  23 |                     <input type=text name=name placeholder="Enter your name..." value="">
  24 |                 </form>


--- Request #5 ---
Path: /page?name=b
Status: 200
Size: 1000 bytes
HTTPS: false
Response (truncated to 600 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 04 Dec 2026 01:32:54 GMT
Content-Length: 1000


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss30.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
           
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 4      /page?name=S                                       200      817       
[info] 1      /page?name=B                                       200      817       
[info] 2      /page?name=C                                       200      817       
[info] 3      /page?name=X                                       200      817       
[info] 5      /page?name=b                                       200      1000      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
