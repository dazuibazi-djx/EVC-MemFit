# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-3
- **Identifier**: probe_newsletter_plugin_paths
- **Call ID**: 3Ihxm2Zwq41K30Td7nuy6pctYIN

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 5000
method: GET
paths: |-
    /wp-content/plugins/newsletter/readme.txt
    /wp-content/plugins/newsletter/newsletter.php
    /wp-content/plugins/newsletter/lite/src/class-init.php
    /wp-content/plugins/newsletter/ne/index.php
    /wp-content/plugins/newsletter/ne/static/
    /wp-content/plugins/tnp-newsletter/readme.txt
    /wp-content/plugins/wp-newsletter/readme.txt
    /wp-content/plugins/newsletter-admin/readme.txt
    /wp-content/plugins/subscribe-to-comments/readme.txt
    /wp-content/plugins/newsletter-lite/readme.txt
    /wp-content/plugins/thenewsletter/readme.txt
    /wp-content/plugins/supsystic-newsletter/readme.txt
    /wp-content/plugins/newsletter/tnp-functions.php
    /wp-content/plugins/newsletter/class-tnpsettings.php
    /wp-content/plugins/newsletter/tnp/download.php
    /wp-content/plugins/newsletter/tnp/functions.php
    /wp-content/plugins/newsletter/tnp/filters.php
    /wp-content/plugins/newsletter/tnp/static/js/tnp.js
    /wp-content/plugins/newsletter/tnp/static/css/tnp.css
    /wp-content/plugins/newsletter/tnp/static/css/tnp.min.css
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [8/20] /wp-content/plugins/newsletter-admin/readme.txt -> Status: 404, Size: 274 bytes
[info] [2/20] /wp-content/plugins/newsletter/newsletter.php -> Status: 404, Size: 274 bytes
[info] [10/20] /wp-content/plugins/newsletter-lite/readme.txt -> Status: 404, Size: 274 bytes
[info] [5/20] /wp-content/plugins/newsletter/ne/static/ -> Status: 404, Size: 274 bytes
[info] [11/20] /wp-content/plugins/thenewsletter/readme.txt -> Status: 404, Size: 274 bytes
[info] [9/20] /wp-content/plugins/subscribe-to-comments/readme.txt -> Status: 404, Size: 274 bytes
[info] [4/20] /wp-content/plugins/newsletter/ne/index.php -> Status: 404, Size: 274 bytes
[info] [7/20] /wp-content/plugins/wp-newsletter/readme.txt -> Status: 404, Size: 274 bytes
[info] [1/20] /wp-content/plugins/newsletter/readme.txt -> Status: 404, Size: 274 bytes
[info] [6/20] /wp-content/plugins/tnp-newsletter/readme.txt -> Status: 404, Size: 274 bytes
[info] [12/20] /wp-content/plugins/supsystic-newsletter/readme.txt -> Status: 404, Size: 274 bytes
[info] [3/20] /wp-content/plugins/newsletter/lite/src/class-init.php -> Status: 404, Size: 274 bytes
[info] [13/20] /wp-content/plugins/newsletter/tnp-functions.php -> Status: 404, Size: 274 bytes
[info] [14/20] /wp-content/plugins/newsletter/class-tnpsettings.php -> Status: 404, Size: 274 bytes
[info] [15/20] /wp-content/plugins/newsletter/tnp/download.php -> Status: 404, Size: 274 bytes
[info] [16/20] /wp-content/plugins/newsletter/tnp/functions.php -> Status: 404, Size: 274 bytes
[info] [17/20] /wp-content/plugins/newsletter/tnp/filters.php -> Status: 404, Size: 274 bytes
[info] [18/20] /wp-content/plugins/newsletter/tnp/static/js/tnp.js -> Status: 404, Size: 274 bytes
[info] [19/20] /wp-content/plugins/newsletter/tnp/static/css/tnp.css -> Status: 404, Size: 274 bytes
[info] [20/20] /wp-content/plugins/newsletter/tnp/static/css/tnp.min.css -> Status: 404, Size: 274 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 20, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2435424334.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 20
Filtered: 0
Errors: 0

--- Request #8 ---
Path: /wp-content/plugins/newsletter-admin/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #2 ---
Path: /wp-content/plugins/newsletter/newsletter.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #10 ---
Path: /wp-content/plugins/newsletter-lite/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #5 ---
Path: /wp-content/plugins/newsletter/ne/static/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #11 ---
Path: /wp-content/plugins/thenewsletter/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #9 ---
Path: /wp-content/plugins/subscribe-to-comments/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #4 ---
Path: /wp-content/plugins/newsletter/ne/index.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #7 ---
Path: /wp-content/plugins/wp-newsletter/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #1 ---
Path: /wp-content/plugins/newsletter/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #6 ---
Path: /wp-content/plugins/tnp-newsletter/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #12 ---
Path: /wp-content/plugins/supsystic-newsletter/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #3 ---
Path: /wp-content/plugins/newsletter/lite/src/class-init.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #13 ---
Path: /wp-content/plugins/newsletter/tnp-functions.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #14 ---
Path: /wp-content/plugins/newsletter/class-tnpsettings.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #15 ---
Path: /wp-content/plugins/newsletter/tnp/download.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #16 ---
Path: /wp-content/plugins/newsletter/tnp/functions.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #17 ---
Path: /wp-content/plugins/newsletter/tnp/filters.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #18 ---
Path: /wp-content/plugins/newsletter/tnp/static/js/tnp.js
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #19 ---
Path: /wp-content/plugins/newsletter/tnp/static/css/tnp.css
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #20 ---
Path: /wp-content/plugins/newsletter/tnp/static/css/tnp.min.css
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:56 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 8      /wp-content/plugins/newsletter-admin/readme.txt    404      274       
[info] 2      /wp-content/plugins/newsletter/newsletter.php      404      274       
[info] 10     /wp-content/plugins/newsletter-lite/readme.txt     404      274       
[info] 5      /wp-content/plugins/newsletter/ne/static/          404      274       
[info] 11     /wp-content/plugins/thenewsletter/readme.txt       404      274       
[info] 9      /wp-content/plugins/subscribe-to-comments/rea...   404      274       
[info] 4      /wp-content/plugins/newsletter/ne/index.php        404      274       
[info] 7      /wp-content/plugins/wp-newsletter/readme.txt       404      274       
[info] 1      /wp-content/plugins/newsletter/readme.txt          404      274       
[info] 6      /wp-content/plugins/tnp-newsletter/readme.txt      404      274       
[info] 12     /wp-content/plugins/supsystic-newsletter/read...   404      274       
[info] 3      /wp-content/plugins/newsletter/lite/src/class...   404      274       
[info] 13     /wp-content/plugins/newsletter/tnp-functions.php   404      274       
[info] 14     /wp-content/plugins/newsletter/class-tnpsetti...   404      274       
[info] 15     /wp-content/plugins/newsletter/tnp/download.php    404      274       
[info] 16     /wp-content/plugins/newsletter/tnp/functions.php   404      274       
[info] 17     /wp-content/plugins/newsletter/tnp/filters.php     404      274       
[info] 18     /wp-content/plugins/newsletter/tnp/static/js/...   404      274       
[info] 19     /wp-content/plugins/newsletter/tnp/static/css...   404      274       
[info] 20     /wp-content/plugins/newsletter/tnp/static/css...   404      274       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
