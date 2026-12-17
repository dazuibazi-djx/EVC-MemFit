# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: test_name_param_reflection
- **Call ID**: 3KYLhciGEQ2ALdT8uTNF84YThFc

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=UNIQUE_MARKER_12345
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32801/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32801/page)
[info] request packet (199 bytes):
GET /page?name=UNIQUE_MARKER_12345 HTTP/1.1
Host: 127.0.0.1:32801
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32801 is open
[info] dns: 114ns, connect: 486.829µs, server: 2.245951406s, total: 2.247510845s
[info] response: HTTP/1.0 200 OK (body size: 1013)
[info] request packet [size:199] saved to /home/djx/yakit-projects/temp/http-request-620833930.txt
[info] response packet [size:1190] saved to /home/djx/yakit-projects/temp/http-response-2665284809.txt
[info] response packet (1190 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 14:41:16 GMT
Content-Length: 1013


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > UNIQUE_MARKER_12345>
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
