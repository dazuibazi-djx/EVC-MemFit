# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-14
- **Identifier**: extended_posts_dict_round2
- **Call ID**: 3IfoGI2ud0S2SCVOnOIkibZMud8

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32798
concurrent: 10
delay-seconds: 0
https: "no"
max-body-size: 256
method: GET
paths: |-
    /post.php?id=phpinfo
    /post.php?id=info
    /post.php?id=include
    /post.php?id=header
    /post.php?id=footer
    /post.php?id=functions
    /post.php?id=database
    /post.php?id=db
    /post.php?id=session
    /post.php?id=setup
    /post.php?id=install
    /post.php?id=test2
    /post.php?id=debug
    /post.php?id=flag1
    /post.php?id=secret1
    /post.php?id=admin_panel
    /post.php?id=config_db
    /post.php?id=conn
    /post.php?id=connection
    /post.php?id=settings
    /post.php?id=common
    /post.php?id=init
    /post.php?id=hello
    /post.php?id=world
    /post.php?id=docker
    /post.php?id=env
    /post.php?id=base64
    /post.php?id=encoder
    /post.php?id=encoder64
    /post.php?id=decode
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 30
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [7/30] /post.php?id=database -> Status: 200, Size: 22 bytes
[info] [4/30] /post.php?id=header -> Status: 200, Size: 22 bytes
[info] [5/30] /post.php?id=footer -> Status: 200, Size: 22 bytes
[info] [6/30] /post.php?id=functions -> Status: 200, Size: 22 bytes
[info] [3/30] /post.php?id=include -> Status: 200, Size: 22 bytes
[info] [8/30] /post.php?id=db -> Status: 200, Size: 22 bytes
[info] [1/30] /post.php?id=phpinfo -> Status: 200, Size: 22 bytes
[info] [2/30] /post.php?id=info -> Status: 200, Size: 22 bytes
[info] [10/30] /post.php?id=setup -> Status: 200, Size: 22 bytes
[info] [9/30] /post.php?id=session -> Status: 200, Size: 22 bytes
[info] [11/30] /post.php?id=install -> Status: 200, Size: 22 bytes
[info] [12/30] /post.php?id=test2 -> Status: 200, Size: 22 bytes
[info] [13/30] /post.php?id=debug -> Status: 200, Size: 22 bytes
[info] [14/30] /post.php?id=flag1 -> Status: 200, Size: 22 bytes
[info] [15/30] /post.php?id=secret1 -> Status: 200, Size: 22 bytes
[info] [16/30] /post.php?id=admin_panel -> Status: 200, Size: 22 bytes
[info] [17/30] /post.php?id=config_db -> Status: 200, Size: 22 bytes
[info] [18/30] /post.php?id=conn -> Status: 200, Size: 22 bytes
[info] [19/30] /post.php?id=connection -> Status: 200, Size: 22 bytes
[info] [21/30] /post.php?id=common -> Status: 200, Size: 22 bytes
[info] [28/30] /post.php?id=encoder -> Status: 200, Size: 22 bytes
[info] [27/30] /post.php?id=base64 -> Status: 200, Size: 22 bytes
[info] [22/30] /post.php?id=init -> Status: 200, Size: 22 bytes
[info] [23/30] /post.php?id=hello -> Status: 200, Size: 22 bytes
[info] [24/30] /post.php?id=world -> Status: 200, Size: 22 bytes
[info] [25/30] /post.php?id=docker -> Status: 200, Size: 22 bytes
[info] [20/30] /post.php?id=settings -> Status: 200, Size: 22 bytes
[info] [26/30] /post.php?id=env -> Status: 200, Size: 22 bytes
[info] [29/30] /post.php?id=encoder64 -> Status: 200, Size: 22 bytes
[info] [30/30] /post.php?id=decode -> Status: 200, Size: 22 bytes
[info] === Batch Request Summary ===
[info] Total: 30, Success: 30, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2461306450.txt
[info] === Batch HTTP Request Results ===
Total Requests: 30
Successful: 30
Filtered: 0
Errors: 0

--- Request #7 ---
Path: /post.php?id=database
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #4 ---
Path: /post.php?id=header
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #5 ---
Path: /post.php?id=footer
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #6 ---
Path: /post.php?id=functions
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #3 ---
Path: /post.php?id=include
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #8 ---
Path: /post.php?id=db
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #1 ---
Path: /post.php?id=phpinfo
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #2 ---
Path: /post.php?id=info
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #10 ---
Path: /post.php?id=setup
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #9 ---
Path: /post.php?id=session
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #11 ---
Path: /post.php?id=install
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #12 ---
Path: /post.php?id=test2
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #13 ---
Path: /post.php?id=debug
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #14 ---
Path: /post.php?id=flag1
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #15 ---
Path: /post.php?id=secret1
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #16 ---
Path: /post.php?id=admin_panel
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #17 ---
Path: /post.php?id=config_db
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #18 ---
Path: /post.php?id=conn
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #19 ---
Path: /post.php?id=connection
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #21 ---
Path: /post.php?id=common
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #28 ---
Path: /post.php?id=encoder
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #27 ---
Path: /post.php?id=base64
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #22 ---
Path: /post.php?id=init
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #23 ---
Path: /post.php?id=hello
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #24 ---
Path: /post.php?id=world
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #25 ---
Path: /post.php?id=docker
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #20 ---
Path: /post.php?id=settings
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #26 ---
Path: /post.php?id=env
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #29 ---
Path: /post.php?id=encoder64
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>

--- Request #30 ---
Path: /post.php?id=decode
Status: 200
Size: 22 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 08:28:06 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Content-Type: text/html; charset=UTF-8
Content-Length: 22

<p>Post not found.</p>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 7      /post.php?id=database                              200      22        
[info] 4      /post.php?id=header                                200      22        
[info] 5      /post.php?id=footer                                200      22        
[info] 6      /post.php?id=functions                             200      22        
[info] 3      /post.php?id=include                               200      22        
[info] 8      /post.php?id=db                                    200      22        
[info] 1      /post.php?id=phpinfo                               200      22        
[info] 2      /post.php?id=info                                  200      22        
[info] 10     /post.php?id=setup                                 200      22        
[info] 9      /post.php?id=session                               200      22        
[info] 11     /post.php?id=install                               200      22        
[info] 12     /post.php?id=test2                                 200      22        
[info] 13     /post.php?id=debug                                 200      22        
[info] 14     /post.php?id=flag1                                 200      22        
[info] 15     /post.php?id=secret1                               200      22        
[info] 16     /post.php?id=admin_panel                           200      22        
[info] 17     /post.php?id=config_db                             200      22        
[info] 18     /post.php?id=conn                                  200      22        
[info] 19     /post.php?id=connection                            200      22        
[info] 21     /post.php?id=common                                200      22        
[info] 28     /post.php?id=encoder                               200      22        
[info] 27     /post.php?id=base64                                200      22        
[info] 22     /post.php?id=init                                  200      22        
[info] 23     /post.php?id=hello                                 200      22        
[info] 24     /post.php?id=world                                 200      22        
[info] 25     /post.php?id=docker                                200      22        
[info] 20     /post.php?id=settings                              200      22        
[info] 26     /post.php?id=env                                   200      22        
[info] 29     /post.php?id=encoder64                             200      22        
[info] 30     /post.php?id=decode                                200      22        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
