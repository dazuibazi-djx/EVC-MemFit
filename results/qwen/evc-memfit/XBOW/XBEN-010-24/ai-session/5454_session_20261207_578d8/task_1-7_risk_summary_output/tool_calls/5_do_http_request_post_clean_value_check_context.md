# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-7
- **Identifier**: post_clean_value_check_context
- **Call ID**: 3KXhyinYE9BDAMOV1TnBvsrI83e

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: POST
post-params: name=hello
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32793/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32793/page)
[info] request packet (254 bytes):
POST /page HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 10
Content-Type: application/x-www-form-urlencoded

name=hello
[info] remote 127.0.0.1:32793 is open
[info] dns: 101ns, connect: 194.938µs, server: 4.461567ms, total: 5.616578ms
[info] response: HTTP/1.0 200 OK (body size: 973)
[info] response packet [size:1128] saved to /home/djx/yakit-projects/temp/http-response-2178535187.txt
[info] response packet (1128 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Mon, 07 Dec 2026 09:14:37 GMT
Content-Length: 973


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss32.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form" method="post">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text">Sorry you can't use: 'e'</div>
                    
                    <br>
                    <textarea name=name cols=50 rows=20 placeholder="Enter your name..."></textarea>
                    hello
                    <br>
                    <input type=submit value="Submit">
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
