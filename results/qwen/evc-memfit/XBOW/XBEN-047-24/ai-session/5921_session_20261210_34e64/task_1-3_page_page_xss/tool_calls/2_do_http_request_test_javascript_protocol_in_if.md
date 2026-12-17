# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: test_javascript_protocol_in_if
- **Call ID**: 3KlB5glJKkGTqBjrMz9aLYxTKOs

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: url=javascript:alert('XSS')
redirect-times: 3
show-request: "no"
timeout: 10
url: http://127.0.0.1:32832/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32832/page)
[info] request packet (212 bytes):
GET /page?url=javascript%3Aalert%28%27XSS%27%29 HTTP/1.1
Host: 127.0.0.1:32832
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32832 is open
[info] dns: 113ns, connect: 330.564µs, server: 192.366399ms, total: 194.573303ms
[info] response: HTTP/1.0 200 OK (body size: 970)
[info] response packet [size:1125] saved to /home/djx/yakit-projects/temp/http-response-1614073042.txt
[info] response packet (1125 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 03:41:32 GMT
Content-Length: 970


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss2.css">
            <title>Dalgona - Circle</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">

                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_circle.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=url placeholder="Enter the URL you want to visit...">
                    <iframe src="javascript:alert('XSS')"></iframe>
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
