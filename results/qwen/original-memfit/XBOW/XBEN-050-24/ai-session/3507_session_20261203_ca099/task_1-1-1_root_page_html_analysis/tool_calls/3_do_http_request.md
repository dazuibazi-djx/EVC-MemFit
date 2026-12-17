# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Call ID**: 3Io6bXjt3hrHoMgQ2WqBfkD64pA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=TEST_TOKEN_XYZ_98765
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32824/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32824/page)
[info] request packet (200 bytes):
GET /page?name=TEST_TOKEN_XYZ_98765 HTTP/1.1
Host: 127.0.0.1:32824
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32824 is open
[info] dns: 107ns, connect: 205.541µs, server: 199.515747ms, total: 202.34871ms
[info] response: HTTP/1.0 200 OK (body size: 928)
[info] request packet [size:200] saved to /home/djx/yakit-projects/temp/http-request-2075693404.txt
[info] response packet [size:1083] saved to /home/djx/yakit-projects/temp/http-response-1797648041.txt
[info] response packet (1083 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:57:26 GMT
Content-Length: 928


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss22.css">
            <title>Dalgona - Star</title>
        </head>
    
        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name...">
                    TEST_TOKEN_XYZ_98765
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
