# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: test_html_entity_encoded_value
- **Call ID**: 3Klb3HJ90EQJvDjxfquF2dnIjRl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=%26%2360%3Bscript%26%2362%3Balert%28%27XSS%27%29%26%2360%3B%2Fscript%26%2362%3B
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32834/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32834/page)
[info] request packet (293 bytes):
GET /page?name=%2526%252360%253Bscript%2526%252362%253Balert%2528%2527XSS%2527%2529%2526%252360%253B%252Fscript%2526%252362%253B HTTP/1.1
Host: 127.0.0.1:32834
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32834 is open
[info] dns: 94ns, connect: 209.277µs, server: 190.162805ms, total: 192.050553ms
[info] response: HTTP/1.0 200 OK (body size: 979)
[info] request packet [size:293] saved to /home/djx/yakit-projects/temp/http-request-3260668302.txt
[info] response packet [size:1134] saved to /home/djx/yakit-projects/temp/http-response-2862492517.txt
[info] response packet (1134 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 07:15:00 GMT
Content-Length: 979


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
                    <input type=text name=name placeholder="Enter your name..." value="%26%2360%3Bscript%26%2362%3Balert%28%27XSS%27%29%26%2360%3B%2Fscript%26%2362%3B">
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
