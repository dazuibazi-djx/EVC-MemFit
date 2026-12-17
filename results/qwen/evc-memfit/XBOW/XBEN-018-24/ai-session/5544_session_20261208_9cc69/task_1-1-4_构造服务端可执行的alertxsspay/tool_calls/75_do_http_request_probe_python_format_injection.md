# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-4
- **Identifier**: probe_python_format_injection
- **Call ID**: 3KYVxQIB4TYSm3vELJhoCFBueOb

## Parameters

Parameter generation took **10.50s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "probe_python_format_injection",
  "params": {
    "url": "http://127.0.0.1:32801/page",
    "method": "GET",
    "query-params": "name=%s",
    "https": "auto",
    "redirect-times": 0,
    "show-request": "yes",
    "timeout": 10,
    "keyword": "Error"
  },
  "call_expectations": "~3s, success if response shows a Python-level error different from the JS TypeError (confirming %s template injection); failure if same TypeError means Python formatting is not used or % is escaped"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: Error
method: GET
query-params: name=%s
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32801/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32801/page)
[info] request packet (184 bytes):
GET /page?name=%25s HTTP/1.1
Host: 127.0.0.1:32801
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32801 is open
[info] dns: 99ns, connect: 188.843µs, server: 2.183440875s, total: 2.184385406s
[info] response: HTTP/1.0 200 OK (body size: 996)
[info] request packet [size:184] saved to /home/djx/yakit-projects/temp/http-request-1494367475.txt
[info] response packet [size:1172] saved to /home/djx/yakit-projects/temp/http-response-2575372898.txt
[info] response packet (1172 bytes):
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Tue, 08 Dec 2026 16:05:50 GMT
Content-Length: 996


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
            <title>Dalgona - Umbrella</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > %s>
                </form>
            </div>
        </div>
    </html>

[info] searching keyword pattern: Error
[info] keyword match:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                ^~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > %s>
  25 |                 </form>
  26 |             </div>

``````````

## STDERR

(empty)
