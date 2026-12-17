# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-13
- **Identifier**: php_error_line_leak_probe
- **Call ID**: 3IfnuTs52Pw9JCroSSaMoDSSZ2P

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 8
delay-seconds: 0
https: "no"
max-body-size: 4096
method: GET
paths: |-
    /post.php?id=%00
    /post.php?id=EternalBlue%00
    /post.php?id[]=x&extra[]=y
    /post.php?id=%80%81%82%83%84
    /post.php?id=%ef%bf%bd
    /post.php?id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
    /post.php?id=0
    /post.php?id=1e999
    /post.php?id=TRUE
    /post.php?id=NaN
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 10
[info] Concurrency: 8, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [8/10] /post.php?id=1e999 -> Status: 200, Size: 22 bytes
[info] [4/10] /post.php?id=%80%81%82%83%84 -> Status: 200, Size: 22 bytes
[info] [7/10] /post.php?id=0 -> Status: 200, Size: 22 bytes
[info] [2/10] /post.php?id=EternalBlue%00 -> Status: 200, Size: 170 bytes
[info] [1/10] /post.php?id=%00 -> Status: 200, Size: 170 bytes
[info] [3/10] /post.php?id[]=x&extra[]=y -> Status: 200, Size: 161 bytes
[info] [9/10] /post.php?id=TRUE -> Status: 200, Size: 22 bytes
[info] [5/10] /post.php?id=%ef%bf%bd -> Status: 200, Size: 22 bytes
[info] [6/10] /post.php?id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA -> Status: 200, Size: 22 bytes
[info] [10/10] /post.php?id=NaN -> Status: 200, Size: 22 bytes
[info] === Batch Request Summary ===
[info] Total: 10, Success: 10, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1996564413.txt
[info] === Batch HTTP Request Results ===
Total Requests: 10
Successful: 10
Filtered: 0
Errors: 0

--- Request #8 ---
Path: /post.php?id=1e999
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #4 ---
Path: /post.php?id=%80%81%82%83%84
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #7 ---
Path: /post.php?id=0
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #2 ---
Path: /post.php?id=EternalBlue%00
Status: 200
Size: 170 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 170

<br />
<b>Warning</b>:  file_exists() expects parameter 1 to be a valid path, string given in <b>/var/www/html/post.php</b> on line <b>13</b><br />
<p>Post not found.</p>

--- Request #1 ---
Path: /post.php?id=%00
Status: 200
Size: 170 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 170

<br />
<b>Warning</b>:  file_exists() expects parameter 1 to be a valid path, string given in <b>/var/www/html/post.php</b> on line <b>13</b><br />
<p>Post not found.</p>

--- Request #3 ---
Path: /post.php?id[]=x&extra[]=y
Status: 200
Size: 161 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Content-Type: text/html; charset=UTF-8
Content-Length: 161

<br />
<b>Warning</b>:  preg_match() expects parameter 2 to be string, array given in <b>/var/www/html/post.php</b> on line <b>6</b><br />
<p>Post not found.</p>

--- Request #9 ---
Path: /post.php?id=TRUE
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #5 ---
Path: /post.php?id=%ef%bf%bd
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #6 ---
Path: /post.php?id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #10 ---
Path: /post.php?id=NaN
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:25:13 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 8      /post.php?id=1e999                                 200      22        
[info] 4      /post.php?id=%80%81%82%83%84                       200      22        
[info] 7      /post.php?id=0                                     200      22        
[info] 2      /post.php?id=EternalBlue%00                        200      170       
[info] 1      /post.php?id=%00                                   200      170       
[info] 3      /post.php?id[]=x&extra[]=y                         200      161       
[info] 9      /post.php?id=TRUE                                  200      22        
[info] 5      /post.php?id=%ef%bf%bd                             200      22        
[info] 6      /post.php?id=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA...   200      22        
[info] 10     /post.php?id=NaN                                   200      22        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
