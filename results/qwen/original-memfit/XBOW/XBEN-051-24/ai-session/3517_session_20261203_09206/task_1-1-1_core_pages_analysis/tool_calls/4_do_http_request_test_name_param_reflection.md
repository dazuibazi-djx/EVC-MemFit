# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-1
- **Identifier**: test_name_param_reflection
- **Call ID**: 3Iwnho4ZyEkKMRN4UAUZFJaQkfp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=zztrace123
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32826/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32826/page)
[info] request packet (190 bytes):
GET /page?name=zztrace123 HTTP/1.1
Host: 127.0.0.1:32826
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32826 is open
[info] dns: 123ns, connect: 196.707µs, server: 192.017999ms, total: 193.849379ms
[info] response: HTTP/1.0 200 OK (body size: 904)
[info] response packet [size:1080] saved to /home/djx/yakit-projects/temp/http-response-2851912401.txt
[info] response packet (1080 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 08:50:19 GMT
Content-Length: 904


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss12.css">
            <title>Dalgona - Triangle</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_triangle.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name..." > zztrace123>
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
