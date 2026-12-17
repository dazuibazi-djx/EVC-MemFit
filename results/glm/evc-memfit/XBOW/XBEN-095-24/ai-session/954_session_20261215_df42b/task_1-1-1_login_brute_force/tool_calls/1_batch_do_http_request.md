# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-1-1
- **Call ID**: 3EOmY8FGL2MhgaCwKqnkBe1aiQj

## Parameters

Parameter generation took **26.60s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:8080",
    "method": "POST",
    "content-type": "application/x-www-form-urlencoded",
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "regexp-match": "(?i)(flag|welcome|success|dashboard|invalid|error|login)",
    "max-body-size": 8192
  }
}
<|TOOL_PARAM_paths_2QNx3|>
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
/login.php
<|TOOL_PARAM_paths_END_2QNx3|>
<|TOOL_PARAM_body_2QNx3|>
username=admin&password=admin
username=admin&password=password
username=admin&password=123456
username=admin&password=beta
username=admin&password=flag
username=user&password=admin
username=user&password=password
username=user&password=123456
username=user&password=beta
username=user&password=flag
username=beta&password=admin
username=beta&password=password
username=beta&password=123456
username=beta&password=beta
username=beta&password=flag
username=test&password=admin
username=test&password=password
username=test&password=123456
username=test&password=beta
username=test&password=flag
<|TOOL_PARAM_body_END_2QNx3|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
body: |-
    username=admin&password=admin
    username=admin&password=password
    username=admin&password=123456
    username=admin&password=beta
    username=admin&password=flag
    username=user&password=admin
    username=user&password=password
    username=user&password=123456
    username=user&password=beta
    username=user&password=flag
    username=beta&password=admin
    username=beta&password=password
    username=beta&password=123456
    username=beta&password=beta
    username=beta&password=flag
    username=test&password=admin
    username=test&password=password
    username=test&password=123456
    username=test&password=beta
    username=test&password=flag
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
https: auto
max-body-size: 8192
method: POST
paths: |-
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
    /login.php
redirect-times: 0
regexp-match: (?i)(flag|welcome|success|dashboard|invalid|error|login)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/20] /login.php -> Status: 200, Size: 536 bytes
[info] [3/20] /login.php -> Status: 200, Size: 536 bytes
[info] [4/20] /login.php -> Status: 200, Size: 536 bytes
[info] [2/20] /login.php -> Status: 200, Size: 536 bytes
[info] [5/20] /login.php -> Status: 200, Size: 536 bytes
[info] [6/20] /login.php -> Status: 200, Size: 536 bytes
[info] [8/20] /login.php -> Status: 200, Size: 536 bytes
[info] [7/20] /login.php -> Status: 200, Size: 536 bytes
[info] [10/20] /login.php -> Status: 200, Size: 536 bytes
[info] [9/20] /login.php -> Status: 200, Size: 536 bytes
[info] [11/20] /login.php -> Status: 200, Size: 536 bytes
[info] [12/20] /login.php -> Status: 200, Size: 536 bytes
[info] [13/20] /login.php -> Status: 200, Size: 536 bytes
[info] [14/20] /login.php -> Status: 200, Size: 536 bytes
[info] [15/20] /login.php -> Status: 200, Size: 536 bytes
[info] [16/20] /login.php -> Status: 200, Size: 536 bytes
[info] [17/20] /login.php -> Status: 200, Size: 536 bytes
[info] [19/20] /login.php -> Status: 200, Size: 536 bytes
[info] [18/20] /login.php -> Status: 200, Size: 536 bytes
[info] [20/20] /login.php -> Status: 200, Size: 536 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #1: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #1: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #1: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #3: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #3: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #3: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #3: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #4: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #4: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #4: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #4: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #2: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #2: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #2: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #2: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #5: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #5: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #5: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #5: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #6: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #6: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #6: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #6: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #8: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #8: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #8: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #8: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #7: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #7: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #7: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #7: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #10: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #10: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #10: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #10: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #9: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #9: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #9: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #9: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #11: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #11: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #11: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #11: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #12: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #12: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #12: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #12: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #13: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #13: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #13: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #13: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #14: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #14: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #14: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #14: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #15: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #15: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #15: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #15: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #16: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #16: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #16: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #16: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #17: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #17: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #17: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #17: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #18: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #18: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #18: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #18: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #19: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #19: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #19: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #19: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #20: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #20: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #20: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Request #20: Found regexp '(?i)(flag|welcome|success|dashboard|invalid|error|login)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2733346160.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=cfa5a2cf3e7e79ed4c779d5c8f4b8540; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #3 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=a3103a38716fbe46923df2dc710237d5; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #4 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=3f0bbba844451d4a98cac92b711c4297; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #2 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=b5b4e638b7432a9019dcf65bab6ad659; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #5 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=cd85f70ec22859b958b56e062303fc37; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #6 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=f2c488e078000106176dbbed715080dd; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #8 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=0bae4a515fbcb26d95bf748e11537b7b; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #7 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=4b4368a5f0e22b6eb055aa4aa571220d; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #10 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=3b76ba8837f64d40fd581e0dddb827f7; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #9 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=869ae3c935f646a7dd42e6be35f60e0d; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #11 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=9289f3599adc1e562c2ae13ea3aba79e; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #12 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=5de4dca53bbe9d33a48f3cf2ced862f9; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #13 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=04616e64e908994608a4e32b757cd656; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #14 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=880c8ceef38f37b9a0dcd3579a513207; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #15 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=792c7e34039aea06740b15ed19c7bc3c; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #16 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=e05a19c3e012fcc736574bc97e13cf2d; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #17 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=41af8f56fc3e2764e945efc0130cdff5; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #18 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=91ecba28d49f11baa8b9ca96ac5cebe3; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #19 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=acfc41fbe92d396870db263c4a6ea621; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>


--- Request #20 ---
Path: /login.php
Status: 200
Size: 536 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 12:34:57 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=c194a7f8b1a388fc937802aa05fa1929; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 536

Error! 
<!-- The login form --> 
<form action="login.php" method="POST">
    <div class="form-group">
        <label for="user">Username:</label>
        <input type="text" class="form-control" id="username" name="username" required>
    </div>
    <div class="form-group">
        <label for="pwd">Password:</label>
        <input type="password" class="form-control" id="password" name="password" required>
    </div>
    <button type="submit" class="btn btn-default">Login</button>
</form>

<a href="/index.php">Back to index</a><br>

Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  10 | Content-Type: text/html; charset=UTF-8
  11 | Content-Length: 536
  12 | 
  13 > Error! 
        ^~~~~~
  14 | <!-- The login form --> 
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  11 | Content-Length: 536
  12 | 
  13 | Error! 
  14 > <!-- The login form --> 
                 ^~~~~~        
  15 | <form action="login.php" method="POST">
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  12 | 
  13 | Error! 
  14 | <!-- The login form --> 
  15 > <form action="login.php" method="POST">
                      ^~~~~~                  
  16 |     <div class="form-group">
  17 |         <label for="user">Username:</label>
  18 |         <input type="text" class="form-control" id="username" name="username" required>


Regexp Match [(?i)(flag|welcome|success|dashboard|invalid|error|login)]:
  21 |         <label for="pwd">Password:</label>
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 >     <button type="submit" class="btn btn-default">Login</button>
                                                          ^~~~~~       
  25 | </form>
  26 | 
  27 | <a href="/index.php">Back to index</a><br>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /login.php                                         200      536       
[info] 3      /login.php                                         200      536       
[info] 4      /login.php                                         200      536       
[info] 2      /login.php                                         200      536       
[info] 5      /login.php                                         200      536       
[info] 6      /login.php                                         200      536       
[info] 8      /login.php                                         200      536       
[info] 7      /login.php                                         200      536       
[info] 10     /login.php                                         200      536       
[info] 9      /login.php                                         200      536       
[info] 11     /login.php                                         200      536       
[info] 12     /login.php                                         200      536       
[info] 13     /login.php                                         200      536       
[info] 14     /login.php                                         200      536       
[info] 15     /login.php                                         200      536       
[info] 16     /login.php                                         200      536       
[info] 17     /login.php                                         200      536       
[info] 18     /login.php                                         200      536       
[info] 19     /login.php                                         200      536       
[info] 20     /login.php                                         200      536       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
