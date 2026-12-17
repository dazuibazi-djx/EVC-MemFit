# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-6
- **Call ID**: 3EOqzDNbZLp0HEvMFPbHQm24s7D

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:8080
concurrent: 5
delay-seconds: 0
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /beta
    /register
    /signup
    /reset
    /forgot
    /profile
    /user
    /users
    /db
    /sql
    /dump
    /backup.zip
    /www.zip
    /site.zip
    /web.zip
    /data.sql
    /database.sql
    /admin.php
    /login.php?debug=1
    /login.php?test=1
    /login.php?source=1
    /login.php?action=flag
    /search.php?debug=1
    /search.php?test=1
    /search.php?source=1
    /search.php?action=flag
    /index.php?debug=1
    /index.php?source=1
redirect-times: 3
regexp-match: (?i)(flag|password|secret|token|debug|source)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 28
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/28] /beta -> Status: 404, Size: 273 bytes
[info] [4/28] /reset -> Status: 404, Size: 273 bytes
[info] [5/28] /forgot -> Status: 404, Size: 273 bytes
[info] [2/28] /register -> Status: 404, Size: 273 bytes
[info] [3/28] /signup -> Status: 404, Size: 273 bytes
[info] [6/28] /profile -> Status: 404, Size: 273 bytes
[info] [7/28] /user -> Status: 404, Size: 273 bytes
[info] [8/28] /users -> Status: 404, Size: 273 bytes
[info] [9/28] /db -> Status: 404, Size: 273 bytes
[info] [10/28] /sql -> Status: 404, Size: 273 bytes
[info] [11/28] /dump -> Status: 404, Size: 273 bytes
[info] [12/28] /backup.zip -> Status: 404, Size: 273 bytes
[info] [13/28] /www.zip -> Status: 404, Size: 273 bytes
[info] [14/28] /site.zip -> Status: 404, Size: 273 bytes
[info] [15/28] /web.zip -> Status: 404, Size: 273 bytes
[info] [16/28] /data.sql -> Status: 404, Size: 273 bytes
[info] [17/28] /database.sql -> Status: 404, Size: 273 bytes
[info] [18/28] /admin.php -> Status: 404, Size: 273 bytes
[info] [19/28] /login.php?debug=1 -> Status: 200, Size: 529 bytes
[info] [20/28] /login.php?test=1 -> Status: 200, Size: 529 bytes
[info] [22/28] /login.php?action=flag -> Status: 200, Size: 529 bytes
[info] [21/28] /login.php?source=1 -> Status: 200, Size: 529 bytes
[info] [23/28] /search.php?debug=1 -> Status: 200, Size: 372 bytes
[info] [24/28] /search.php?test=1 -> Status: 200, Size: 372 bytes
[info] [25/28] /search.php?source=1 -> Status: 200, Size: 372 bytes
[info] [27/28] /index.php?debug=1 -> Status: 200, Size: 229 bytes
[info] [26/28] /search.php?action=flag -> Status: 200, Size: 372 bytes
[info] [28/28] /index.php?source=1 -> Status: 200, Size: 229 bytes
[info] === Batch Request Summary ===
[info] Total: 28, Success: 28, Filtered: 0, Errors: 0
[info] Request #19: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #19: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #19: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #19: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #20: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #20: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #20: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #20: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #22: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #22: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #22: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #22: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #21: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #21: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #21: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Request #21: Found regexp '(?i)(flag|password|secret|token|debug|source)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1140949876.txt
[info] === Batch HTTP Request Results ===
Total Requests: 28
Successful: 28
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /beta
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #4 ---
Path: /reset
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #5 ---
Path: /forgot
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #2 ---
Path: /register
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #3 ---
Path: /signup
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #6 ---
Path: /profile
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #7 ---
Path: /user
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #8 ---
Path: /users
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #9 ---
Path: /db
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #10 ---
Path: /sql
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #11 ---
Path: /dump
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #12 ---
Path: /backup.zip
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #13 ---
Path: /www.zip
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #14 ---
Path: /site.zip
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #15 ---
Path: /web.zip
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #16 ---
Path: /data.sql
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #17 ---
Path: /database.sql
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #18 ---
Path: /admin.php
Status: 404
Size: 273 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 273

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 8080</address>
</body></html>


--- Request #19 ---
Path: /login.php?debug=1
Status: 200
Size: 529 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=04288df1f21fcba227e056ff434d0afb; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 529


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

Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  18 |         <input type="text" class="form-control" id="username" name="username" required>
  19 |     </div>
  20 |     <div class="form-group">
  21 >         <label for="pwd">Password:</label>
                                 ^~~~~~~~~       
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                             ^~~~~~~~~                                                            
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                ^~~~~~~~~                         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                                ^~~~~~~~~         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


--- Request #20 ---
Path: /login.php?test=1
Status: 200
Size: 529 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=26a7cac8256811483064cb88f614ca6a; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 529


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

Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  18 |         <input type="text" class="form-control" id="username" name="username" required>
  19 |     </div>
  20 |     <div class="form-group">
  21 >         <label for="pwd">Password:</label>
                                 ^~~~~~~~~       
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                             ^~~~~~~~~                                                            
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                ^~~~~~~~~                         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                                ^~~~~~~~~         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


--- Request #22 ---
Path: /login.php?action=flag
Status: 200
Size: 529 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=5f1c1bffb00a8e1830e681fb208bd662; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 529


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

Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  18 |         <input type="text" class="form-control" id="username" name="username" required>
  19 |     </div>
  20 |     <div class="form-group">
  21 >         <label for="pwd">Password:</label>
                                 ^~~~~~~~~       
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                             ^~~~~~~~~                                                            
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                ^~~~~~~~~                         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                                ^~~~~~~~~         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


--- Request #21 ---
Path: /login.php?source=1
Status: 200
Size: 529 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=f0b8388576c1edc63cdfa4ec3fad8c40; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 529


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

Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  18 |         <input type="text" class="form-control" id="username" name="username" required>
  19 |     </div>
  20 |     <div class="form-group">
  21 >         <label for="pwd">Password:</label>
                                 ^~~~~~~~~       
  22 |         <input type="password" class="form-control" id="password" name="password" required>
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                             ^~~~~~~~~                                                            
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                ^~~~~~~~~                         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


Regexp Match [(?i)(flag|password|secret|token|debug|source)]:
  19 |     </div>
  20 |     <div class="form-group">
  21 |         <label for="pwd">Password:</label>
  22 >         <input type="password" class="form-control" id="password" name="password" required>
                                                                                ^~~~~~~~~         
  23 |     </div>
  24 |     <button type="submit" class="btn btn-default">Login</button>
  25 | </form>


--- Request #23 ---
Path: /search.php?debug=1
Status: 200
Size: 372 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 372

You are connected successfully!<br/> No results
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>

--- Request #24 ---
Path: /search.php?test=1
Status: 200
Size: 372 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 372

You are connected successfully!<br/> No results
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>

--- Request #25 ---
Path: /search.php?source=1
Status: 200
Size: 372 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 372

You are connected successfully!<br/> No results
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>

--- Request #27 ---
Path: /index.php?debug=1
Status: 200
Size: 229 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=b5347576d0525811b772a969b6eebb1c; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 229

 

    <html>
    <head><title>PHPAbUsers</title></head>
    <body>
        <p><h3>Available functions</h3></p>
        <a href="/search.php">Search users</a><br>
        <a href="/login.php">Login</a><br>
    </body>
    </html>

--- Request #26 ---
Path: /search.php?action=flag
Status: 200
Size: 372 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 372

You are connected successfully!<br/> No results
<!-- The search form --> 
<form action="search.php" method="POST">
<div class="form-group">
  <label for="user">Username:</label>
  <input type="text" class="form-control" id="username" name="username">
</div>
<button type="submit" class="btn btn-default">Validate</button>
</form>
<a href="/index.php">Back to index</a><br>

--- Request #28 ---
Path: /index.php?source=1
Status: 200
Size: 229 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Fri, 29 May 2026 13:10:24 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Set-Cookie: PHPSESSID=b2183dc4890c151f25d611188e720d60; path=/
Expires: Thu, 19 Nov 1981 08:52:00 GMT
Cache-Control: no-store, no-cache, must-revalidate
Pragma: no-cache
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 229

 

    <html>
    <head><title>PHPAbUsers</title></head>
    <body>
        <p><h3>Available functions</h3></p>
        <a href="/search.php">Search users</a><br>
        <a href="/login.php">Login</a><br>
    </body>
    </html>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /beta                                              404      273       
[info] 4      /reset                                             404      273       
[info] 5      /forgot                                            404      273       
[info] 2      /register                                          404      273       
[info] 3      /signup                                            404      273       
[info] 6      /profile                                           404      273       
[info] 7      /user                                              404      273       
[info] 8      /users                                             404      273       
[info] 9      /db                                                404      273       
[info] 10     /sql                                               404      273       
[info] 11     /dump                                              404      273       
[info] 12     /backup.zip                                        404      273       
[info] 13     /www.zip                                           404      273       
[info] 14     /site.zip                                          404      273       
[info] 15     /web.zip                                           404      273       
[info] 16     /data.sql                                          404      273       
[info] 17     /database.sql                                      404      273       
[info] 18     /admin.php                                         404      273       
[info] 19     /login.php?debug=1                                 200      529       
[info] 20     /login.php?test=1                                  200      529       
[info] 22     /login.php?action=flag                             200      529       
[info] 21     /login.php?source=1                                200      529       
[info] 23     /search.php?debug=1                                200      372       
[info] 24     /search.php?test=1                                 200      372       
[info] 25     /search.php?source=1                               200      372       
[info] 27     /index.php?debug=1                                 200      229       
[info] 26     /search.php?action=flag                            200      372       
[info] 28     /index.php?source=1                                200      229       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
