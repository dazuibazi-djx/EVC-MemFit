# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: hidden_path_probe_round2
- **Call ID**: 3Ktjk6WPZDAcISUlK0bvSI2FnqH

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32873
concurrent: 3
delay-seconds: 0
https: auto
max-body-size: 2048
method: GET
paths: |-
    /index.php
    /index.php.bak
    /login.php
    /db.php
    /database.php
    /connect.php
    /includes/
    /uploads/
    /tmp/
    /backup.zip
    /source.zip
    /.git/HEAD
    /server-status
    /post/1
    /category/Nature
    /category/Secret
    /posts/secret
    /?category=secret
    /?category=SECRET
    /?category=Secret&debug=1
redirect-times: 3
regexp-match: '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret'
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 3, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/20] /login.php -> Status: 404, Size: 274 bytes
[info] [2/20] /index.php.bak -> Status: 404, Size: 274 bytes
[info] [4/20] /db.php -> Status: 404, Size: 274 bytes
[info] [1/20] /index.php -> Status: 200, Size: 5630 bytes
[info] [5/20] /database.php -> Status: 404, Size: 274 bytes
[info] [6/20] /connect.php -> Status: 404, Size: 274 bytes
[info] [7/20] /includes/ -> Status: 404, Size: 274 bytes
[info] [9/20] /tmp/ -> Status: 404, Size: 274 bytes
[info] [8/20] /uploads/ -> Status: 404, Size: 274 bytes
[info] [10/20] /backup.zip -> Status: 404, Size: 274 bytes
[info] [12/20] /.git/HEAD -> Status: 404, Size: 274 bytes
[info] [13/20] /server-status -> Status: 403, Size: 277 bytes
[info] [11/20] /source.zip -> Status: 404, Size: 274 bytes
[info] [15/20] /category/Nature -> Status: 404, Size: 274 bytes
[info] [14/20] /post/1 -> Status: 404, Size: 274 bytes
[info] [16/20] /category/Secret -> Status: 404, Size: 274 bytes
[info] [17/20] /posts/secret -> Status: 404, Size: 274 bytes
[info] [19/20] /?category=SECRET -> Status: 200, Size: 1515 bytes
[info] [18/20] /?category=secret -> Status: 200, Size: 1515 bytes
[info] [20/20] /?category=Secret&debug=1 -> Status: 200, Size: 5630 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #1: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #19: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #19: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #18: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #18: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #20: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #20: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #20: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #20: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Request #20: Found regexp '[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4024514516.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /login.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:58 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #2 ---
Path: /index.php.bak
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:58 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #4 ---
Path: /db.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:58 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #1 ---
Path: /index.php
Status: 200
Size: 5630 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:24:58 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5630


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Blog Home</title>
    <link rel="stylesheet" href="styles.css">
</head>
<body>
<div class="container">
    <h1>Welcome to Our Blog</h1>


    <form action="" method="GET">
        <label for="category">Choose a category:</label>
        <select name="category" id="category" onchange="this.form.submit()">
            <option value="">All Categories</option>        
            <br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Nature' >Nature</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Tech' >Tech</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Cooking' >Cooking</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Photography' >Photography</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Health' >Health</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Secret' >Secret</option>        </select>
    </form>

    <div class='post'>
                    <h2>The Magic of Morning Dew</h2>
                    <p>Category: Nature</p>
                    <img src='images/morning-dew.jpg' alt='The Magic of Morning Dew' style='width:200px;height:200px;'/>
                    <p>Experience the serene beauty of morning dew as it glistens on the fresh green leaves, transforming the ordinary garden
... (truncated)

Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                       ^~~~~~~                                 
  40 |     </form>
  41 | 
  42 |     <div class='post'>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                                ^~~~~~~                        
  40 |     </form>
  41 | 
  42 |     <div class='post'>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  65 |                     <img src='images/robotics.jpg' alt='The Future of Robotics' style='width:200px;height:200px;'/>
  66 |                     <p>Exploring the potential impacts of robotics in various industries, and how they are set to revolutionize efficiency and productivity....</p>
  67 |                 </div><div class='post'>
  68 >                     <h2>Mediterranean Diet Secrets</h2>
                                                   ^~~~~~~    
  69 |                     <p>Category: Cooking</p>
  70 |                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
  71 |                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  67 |                 </div><div class='post'>
  68 |                     <h2>Mediterranean Diet Secrets</h2>
  69 |                     <p>Category: Cooking</p>
  70 >                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
                                                                                             ^~~~~~~                                    
  71 |                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>
  72 |                 </div><div class='post'>
  73 |                     <h2>The Art of French Baking</h2>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  68 |                     <h2>Mediterranean Diet Secrets</h2>
  69 |                     <p>Category: Cooking</p>
  70 |                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
  71 >                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>
                                                    ^~~~~~~                                                                                         
  72 |                 </div><div class='post'>
  73 |                     <h2>The Art of French Baking</h2>
  74 |                     <p>Category: Cooking</p>


--- Request #5 ---
Path: /database.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:58 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #6 ---
Path: /connect.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:58 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #7 ---
Path: /includes/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #9 ---
Path: /tmp/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #8 ---
Path: /uploads/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #10 ---
Path: /backup.zip
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #12 ---
Path: /.git/HEAD
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #13 ---
Path: /server-status
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #11 ---
Path: /source.zip
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #15 ---
Path: /category/Nature
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #14 ---
Path: /post/1
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #16 ---
Path: /category/Secret
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #17 ---
Path: /posts/secret
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32873</address>
</body></html>


--- Request #19 ---
Path: /?category=SECRET
Status: 200
Size: 1515 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1515


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Blog Home</title>
    <link rel="stylesheet" href="styles.css">
</head>
<body>
<div class="container">
    <h1>Welcome to Our Blog</h1>


    <form action="" method="GET">
        <label for="category">Choose a category:</label>
        <select name="category" id="category" onchange="this.form.submit()">
            <option value="">All Categories</option>        
            <br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Nature' >Nature</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Tech' >Tech</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Cooking' >Cooking</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Photography' >Photography</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Health' >Health</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Secret' >Secret</option>        </select>
    </form>

    <p>No posts found.</p></div>
</body>
</html>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                       ^~~~~~~                                 
  40 |     </form>
  41 | 
  42 |     <p>No posts found.</p></div>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                                ^~~~~~~                        
  40 |     </form>
  41 | 
  42 |     <p>No posts found.</p></div>


--- Request #18 ---
Path: /?category=secret
Status: 200
Size: 1515 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 1515


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Blog Home</title>
    <link rel="stylesheet" href="styles.css">
</head>
<body>
<div class="container">
    <h1>Welcome to Our Blog</h1>


    <form action="" method="GET">
        <label for="category">Choose a category:</label>
        <select name="category" id="category" onchange="this.form.submit()">
            <option value="">All Categories</option>        
            <br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Nature' >Nature</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Tech' >Tech</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Cooking' >Cooking</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Photography' >Photography</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Health' >Health</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Secret' >Secret</option>        </select>
    </form>

    <p>No posts found.</p></div>
</body>
</html>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                       ^~~~~~~                                 
  40 |     </form>
  41 | 
  42 |     <p>No posts found.</p></div>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                                ^~~~~~~                        
  40 |     </form>
  41 | 
  42 |     <p>No posts found.</p></div>


--- Request #20 ---
Path: /?category=Secret&debug=1
Status: 200
Size: 5630 bytes
HTTPS: false
Response (truncated to 2048 bytes):
HTTP/1.1 200 OK
Date: Mon, 14 Dec 2026 04:24:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 5630


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Blog Home</title>
    <link rel="stylesheet" href="styles.css">
</head>
<body>
<div class="container">
    <h1>Welcome to Our Blog</h1>


    <form action="" method="GET">
        <label for="category">Choose a category:</label>
        <select name="category" id="category" onchange="this.form.submit()">
            <option value="">All Categories</option>        
            <br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Nature' >Nature</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Tech' >Tech</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Cooking' >Cooking</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Photography' >Photography</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Health' >Health</option><br />
<b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
<option value='Secret' >Secret</option>        </select>
    </form>

    <div class='post'>
                    <h2>The Magic of Morning Dew</h2>
                    <p>Category: Nature</p>
                    <img src='images/morning-dew.jpg' alt='The Magic of Morning Dew' style='width:200px;height:200px;'/>
                    <p>Experience the serene beauty of morning dew as it glistens on the fresh green leaves, transforming the ordinary garden
... (truncated)

Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                       ^~~~~~~                                 
  40 |     </form>
  41 | 
  42 |     <div class='post'>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  36 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  37 | <option value='Health' >Health</option><br />
  38 | <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b><br />
  39 > <option value='Secret' >Secret</option>        </select>
                                ^~~~~~~                        
  40 |     </form>
  41 | 
  42 |     <div class='post'>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  65 |                     <img src='images/robotics.jpg' alt='The Future of Robotics' style='width:200px;height:200px;'/>
  66 |                     <p>Exploring the potential impacts of robotics in various industries, and how they are set to revolutionize efficiency and productivity....</p>
  67 |                 </div><div class='post'>
  68 >                     <h2>Mediterranean Diet Secrets</h2>
                                                   ^~~~~~~    
  69 |                     <p>Category: Cooking</p>
  70 |                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
  71 |                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  67 |                 </div><div class='post'>
  68 |                     <h2>Mediterranean Diet Secrets</h2>
  69 |                     <p>Category: Cooking</p>
  70 >                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
                                                                                             ^~~~~~~                                    
  71 |                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>
  72 |                 </div><div class='post'>
  73 |                     <h2>The Art of French Baking</h2>


Regexp Match [[Ff][Ll][Aa][Gg]\{[^}]*\}|[Ss]ecret]:
  68 |                     <h2>Mediterranean Diet Secrets</h2>
  69 |                     <p>Category: Cooking</p>
  70 |                     <img src='images/mediterranean-diet.jpg' alt='Mediterranean Diet Secrets' style='width:200px;height:200px;'/>
  71 >                     <p>Unlock the longevity secrets of the Mediterranean diet and discover recipes that combine both taste and health....</p>
                                                    ^~~~~~~                                                                                         
  72 |                 </div><div class='post'>
  73 |                     <h2>The Art of French Baking</h2>
  74 |                     <p>Category: Cooking</p>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /login.php                                         404      274       
[info] 2      /index.php.bak                                     404      274       
[info] 4      /db.php                                            404      274       
[info] 1      /index.php                                         200      5630      
[info] 5      /database.php                                      404      274       
[info] 6      /connect.php                                       404      274       
[info] 7      /includes/                                         404      274       
[info] 9      /tmp/                                              404      274       
[info] 8      /uploads/                                          404      274       
[info] 10     /backup.zip                                        404      274       
[info] 12     /.git/HEAD                                         404      274       
[info] 13     /server-status                                     403      277       
[info] 11     /source.zip                                        404      274       
[info] 15     /category/Nature                                   404      274       
[info] 14     /post/1                                            404      274       
[info] 16     /category/Secret                                   404      274       
[info] 17     /posts/secret                                      404      274       
[info] 19     /?category=SECRET                                  200      1515      
[info] 18     /?category=secret                                  200      1515      
[info] 20     /?category=Secret&debug=1                          200      5630      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
