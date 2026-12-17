# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: test_name_param_reflection
- **Call ID**: 3KlYxX6uIf8z6t6V43M8fizawlZ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=TEST_MARKER_XYZ
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32834/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32834/page)
[info] request packet (195 bytes):
GET /page?name=TEST_MARKER_XYZ HTTP/1.1
Host: 127.0.0.1:32834
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32834 is open
[info] dns: 93ns, connect: 436.768µs, server: 180.067302ms, total: 181.914752ms
[info] response: HTTP/1.0 200 OK (body size: 915)
[info] request packet [size:195] saved to /home/djx/yakit-projects/temp/http-request-2441617896.txt
[info] response packet [size:1070] saved to /home/djx/yakit-projects/temp/http-response-1741437805.txt
[info] response packet (1070 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 06:57:48 GMT
Content-Length: 915


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss15.css">
            <title>Dalgona - Triangle</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_triangle.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name..." value="TEST_MARKER_XYZ">
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
