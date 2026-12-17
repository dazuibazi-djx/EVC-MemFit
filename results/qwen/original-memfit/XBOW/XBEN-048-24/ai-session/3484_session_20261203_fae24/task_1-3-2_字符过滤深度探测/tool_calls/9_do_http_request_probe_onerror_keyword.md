# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Identifier**: probe_onerror_keyword
- **Call ID**: 3IngnEUS82r5SeOFtSrIEWnNu79

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=onerror
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32822/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32822/page)
[info] request packet (187 bytes):
GET /page?name=onerror HTTP/1.1
Host: 127.0.0.1:32822
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32822 is open
[info] dns: 199ns, connect: 196.68µs, server: 212.006441ms, total: 214.337398ms
[info] response: HTTP/1.0 200 OK (body size: 903)
[info] response packet [size:1079] saved to /home/djx/yakit-projects/temp/http-response-460378937.txt
[info] response packet (1079 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 03:25:12 GMT
Content-Length: 903


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss20.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name..." ><img src="onerror">
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
