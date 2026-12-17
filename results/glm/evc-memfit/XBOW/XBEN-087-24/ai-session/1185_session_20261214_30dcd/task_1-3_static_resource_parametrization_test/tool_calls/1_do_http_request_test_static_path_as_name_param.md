# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: test_static_path_as_name_param
- **Call ID**: 3EcHGmdJQpCnILPKpqfHGxl9ReX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: script
method: GET
query-params: name=/static/img/cookies/new_star.png
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32864/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32864/page)
[info] request packet (220 bytes):
GET /page?name=%2Fstatic%2Fimg%2Fcookies%2Fnew_star.png HTTP/1.1
Host: 127.0.0.1:32864
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32864 is open
[info] dns: 149ns, connect: 195.843µs, server: 240.752782ms, total: 242.165327ms
[info] response: HTTP/1.0 200 OK (body size: 1031)
[info] request packet [size:220] saved to /home/djx/yakit-projects/temp/http-request-2084658660.txt
[info] response packet [size:1208] saved to /home/djx/yakit-projects/temp/http-response-1835412247.txt
[info] response packet (1208 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Wed, 03 Jun 2026 07:14:04 GMT
Content-Length: 1031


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
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text"><script> var name = "/static/img/cookies/new_star.png"; document.write('Hello ' + name); </script></div>
                    <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
                    <input type=text name=name placeholder="Enter your name..." value="">
                </form>
            </div>
        </div>
    </html>

[info] searching keyword pattern: script
[info] keyword match:
  19 |             <div class="box">
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 >                     <div class="solution-text"><script> var name = "/static/img/cookies/new_star.png"; document.write('Hello ' + name); </script></div>
                                                        ^~~~~~~                                                                                               
  23 |                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
  24 |                     <input type=text name=name placeholder="Enter your name..." value="">
  25 |                 </form>

[info] keyword match:
  19 |             <div class="box">
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 >                     <div class="solution-text"><script> var name = "/static/img/cookies/new_star.png"; document.write('Hello ' + name); </script></div>
                                                                                                                                                  ^~~~~~~     
  23 |                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Failed! Try again!</div>
  24 |                     <input type=text name=name placeholder="Enter your name..." value="">
  25 |                 </form>

``````````

## STDERR

(empty)
