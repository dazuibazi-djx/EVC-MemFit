# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-2
- **Identifier**: negative_baseline_request
- **Call ID**: 3ENylUnxjHOhEtgKpxxSTltHp0G

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: onload
method: GET
query-params: name=SAFE_PLACEHOLDER_12345
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32809/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32809/page)
[info] request packet (202 bytes):
GET /page?name=SAFE_PLACEHOLDER_12345 HTTP/1.1
Host: 127.0.0.1:32809
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32809 is open
[info] dns: 413ns, connect: 139.25µs, server: 174.207778ms, total: 176.066203ms
[info] response: HTTP/1.0 200 OK (body size: 922)
[info] request packet [size:202] saved to /home/djx/yakit-projects/temp/http-request-4114919349.txt
[info] response packet [size:1077] saved to /home/djx/yakit-projects/temp/http-response-309065501.txt
[info] response packet (1077 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Fri, 29 May 2026 05:44:32 GMT
Content-Length: 922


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
                    <input type=text name=name placeholder="Enter your name..." value="SAFE_PLACEHOLDER_12345">
                </form>
            </div>
        </div>
    </html>

[info] searching keyword pattern: onload
``````````

## STDERR

(empty)
