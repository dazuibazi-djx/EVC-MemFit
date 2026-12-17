# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Call ID**: 3ETRG8dZKduUxbeYquRpe7Ehf0I

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32830
concurrent: 1
delay-seconds: 0.5
https: auto
max-body-size: 4096
method: GET
paths: |-
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
    /page?name=test
redirect-times: 0
regexp-match: (?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 1, Delay: 0.50s, Timeout: 10s
[info] Delay specified, forcing sequential execution (concurrent=1)
[info] Starting sequential batch requests...
[info] [1/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [2/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [3/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [4/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [5/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [6/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [7/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [8/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [9/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] [10/10] /page?name=test -> Status: 200, Size: 998 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #1: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #1: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #1: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #1: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #1: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #2: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #2: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #2: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #2: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #2: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #2: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #3: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #3: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #3: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #3: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #3: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #3: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #4: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #4: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #4: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #4: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #4: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #4: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #5: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #5: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #5: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #5: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #5: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #5: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #6: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #6: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #6: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #6: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #6: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #6: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #7: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #7: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #7: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #7: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #7: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #7: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #8: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #8: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #8: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #8: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #8: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #8: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #9: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #9: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #9: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #9: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #9: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #9: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #10: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #10: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #10: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #10: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #10: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Request #10: Found regexp '(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1913448606.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:07:57 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:07:57 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #2 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:07:59 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:07:59 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #3 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:02 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:02 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #4 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:05 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:05 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #5 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:08 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:08 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #6 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:10 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:10 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #7 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:13 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:13 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #8 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:16 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:16 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #9 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:18 GMT
Content-Length: 998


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
                    <input type=text name=name placeholder="Enter your name..." > test>
                </form>
            </div>
        </div>
    </html>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
   1 | HTTP/1.0 200 OK
   2 | Content-Type: text/html; charset=utf-8
   3 > X-XSS-Protection: 0
          ^~~~             
   4 | Server: Werkzeug/1.0.1 Python/2.7.18
   5 | Date: Sun, 31 May 2026 04:08:18 GMT
   6 | Content-Length: 998


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                            ^~~~          
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  10 |         <head>
  11 |             <link rel="shortcut icon" href="static/assets/fav-icon.png">
  12 |             <link rel="stylesheet" type="text/css" href="static/css/style.css">
  13 >             <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
                                                                                ^~~~      
  14 |             <title>Dalgona - Umbrella</title>
  15 |         </head>
  16 | 


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                ^~~~~                                                                                                                      
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                            ^~~~~~~~~~                                                                                     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


Regexp Match [(?i)(flag|success|correct|congratulations|Failed|Oops|TypeError|XSS)]:
  20 |                 <form class="box-form">
  21 |                     <img class="text-img" src="static/img/logo5_white.png">
  22 |                     
  23 >                     <div class="solution-text"><img src="static/img/cookies/error_umbrella.png" alt="Fail" width="150" height="150"><br>Oops! You did an alert with TypeError: Attempting to change the setter of an unconfigurable property. instead of "XSS"</div>
                                                                                                                                                                                                                                                                  ^~~~     
  24 |                     <input type=text name=name placeholder="Enter your name..." > test>
  25 |                 </form>
  26 |             </div>


--- Request #10 ---
Path: /page?name=test
Status: 200
Size: 998 bytes
HTTPS: false
Response:
HTTP/1.0 200 OK
Content-Type: text/html; charset=utf-8
X-XSS-Protection: 0
Server: Werkzeug/1.0.1 Python/2.7.18
Date: Sun, 31 May 2026 04:08:21 GMT
Content-Length: 998


    <html>
        <head>
            <link rel="shortcut icon" href="static/assets/fav-icon.png">
            <link rel="stylesheet" type="text/css" href="static/css/style.css">
            <link rel="stylesheet" type="text/css" href="static/css/xss/xss31.css">
            <title>Dalgona - Umbrella
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /page?name=test                                    200      998       
[info] 2      /page?name=test                                    200      998       
[info] 3      /page?name=test                                    200      998       
[info] 4      /page?name=test                                    200      998       
[info] 5      /page?name=test                                    200      998       
[info] 6      /page?name=test                                    200      998       
[info] 7      /page?name=test                                    200      998       
[info] 8      /page?name=test                                    200      998       
[info] 9      /page?name=test                                    200      998       
[info] 10     /page?name=test                                    200      998       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
